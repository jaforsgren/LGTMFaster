package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/AzureAD/microsoft-authentication-library-for-go/apps/cache"
	"github.com/AzureAD/microsoft-authentication-library-for-go/apps/public"
	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

const (
	entraAuthorityBaseURL = "https://login.microsoftonline.com/"
	// azureDevOpsScope asks for every delegated Azure DevOps permission the app registration
	// holds; 499b84ac-… is the Azure DevOps resource ID.
	azureDevOpsScope = "499b84ac-1321-427f-aa17-267ca6975798/.default"
)

// Entra error codes that mean the stored refresh token can no longer be used, or that the user
// turned the sign-in down.
var (
	entraSignInRequiredCodes = []string{"invalid_grant", "interaction_required", "consent_required", "login_required"}
	entraDeniedCodes         = []string{"authorization_declined", "access_denied"}
	entraExpiredCodes        = []string{"expired_token", "code_expired"}
)

// AzureAuthenticator signs in to Azure DevOps through Microsoft Entra ID with MSAL's device code
// flow. Each account has its own MSAL client and token cache, persisted in the credential store
// under the account's ID, so accounts never share tokens. Entra access tokens last about an hour;
// MSAL renews them silently with the cached refresh token.
type AzureAuthenticator struct {
	clientID      string
	defaultTenant string
	store         CredentialStore
}

func NewAzureAuthenticator(clientID, defaultTenant string, store CredentialStore) *AzureAuthenticator {
	if defaultTenant == "" {
		defaultTenant = domain.DefaultAzureTenant
	}
	return &AzureAuthenticator{clientID: clientID, defaultTenant: defaultTenant, store: store}
}

func (a *AzureAuthenticator) Provider() domain.ProviderType {
	return domain.ProviderAzureDevOps
}

func (a *AzureAuthenticator) StartLogin(ctx context.Context, accountID string, options LoginOptions) (Login, error) {
	client, err := a.newClient(accountID, firstNonEmpty(options.TenantID, a.defaultTenant))
	if err != nil {
		return nil, err
	}
	deviceCode, err := client.AcquireTokenByDeviceCode(ctx, []string{azureDevOpsScope})
	if err != nil {
		return nil, fmt.Errorf("failed to start the Microsoft sign-in: %w", describeEntraError(err))
	}
	return &azureLogin{deviceCode: deviceCode}, nil
}

func (a *AzureAuthenticator) TokenSource(account domain.Account) TokenSource {
	return &azureTokenSource{
		authenticator: a,
		accountID:     account.ID,
		tenant:        firstNonEmpty(account.TenantID, a.defaultTenant),
	}
}

func (a *AzureAuthenticator) newClient(accountID, tenant string) (public.Client, error) {
	if a.clientID == "" {
		return public.Client{}, fmt.Errorf("%w for Microsoft sign-in (set %s or AzureClientID in settings)", ErrClientIDMissing, azureClientIDEnv)
	}
	client, err := public.New(a.clientID,
		public.WithAuthority(entraAuthorityBaseURL+tenant),
		public.WithCache(&msalCache{accountID: accountID, store: a.store}))
	if err != nil {
		return public.Client{}, fmt.Errorf("failed to create the Microsoft sign-in client: %w", err)
	}
	return client, nil
}

type azureLogin struct {
	deviceCode public.DeviceCode
}

func (l *azureLogin) DeviceCode() DeviceCode {
	return DeviceCode{
		VerificationURL: l.deviceCode.Result.VerificationURL,
		UserCode:        l.deviceCode.Result.UserCode,
		ExpiresAt:       l.deviceCode.Result.ExpiresOn,
	}
}

func (l *azureLogin) Wait(ctx context.Context) (Identity, error) {
	result, err := l.deviceCode.AuthenticationResult(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return Identity{}, ctx.Err()
		}
		return Identity{}, describeEntraError(err)
	}
	return Identity{
		Username:    result.Account.PreferredUsername,
		DisplayName: result.IDToken.Name,
		TenantID:    result.Account.Realm,
	}, nil
}

type azureTokenSource struct {
	authenticator *AzureAuthenticator
	accountID     string
	tenant        string
	once          sync.Once
	client        public.Client
	clientErr     error
}

func (s *azureTokenSource) Token(ctx context.Context) (Token, error) {
	s.once.Do(func() {
		s.client, s.clientErr = s.authenticator.newClient(s.accountID, s.tenant)
	})
	if s.clientErr != nil {
		return Token{}, s.clientErr
	}

	accounts, err := s.client.Accounts(ctx)
	if err != nil {
		return Token{}, fmt.Errorf("failed to read the Microsoft token cache: %w", err)
	}
	if len(accounts) == 0 {
		return Token{}, fmt.Errorf("%w: no cached Microsoft sign-in", ErrSignInRequired)
	}

	result, err := s.client.AcquireTokenSilent(ctx, []string{azureDevOpsScope}, public.WithSilentAccount(accounts[0]))
	if err != nil {
		return Token{}, describeEntraError(err)
	}
	return Token{AccessToken: result.AccessToken, ExpiresAt: result.ExpiresOn}, nil
}

// msalCache persists one account's MSAL token cache in the credential store.
type msalCache struct {
	accountID string
	store     CredentialStore
}

func (c *msalCache) Replace(ctx context.Context, unmarshaler cache.Unmarshaler, _ cache.ReplaceHints) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := c.store.Load(c.accountID)
	if errors.Is(err, ErrCredentialsNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return unmarshaler.Unmarshal(data)
}

func (c *msalCache) Export(ctx context.Context, marshaler cache.Marshaler, _ cache.ExportHints) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := marshaler.Marshal()
	if err != nil {
		return err
	}
	return c.store.Save(c.accountID, data)
}

// describeEntraError classifies MSAL errors by the OAuth error code in their message, the only
// place MSAL Go exposes it.
func describeEntraError(err error) error {
	message := err.Error()
	switch {
	case containsAny(message, entraDeniedCodes):
		return ErrLoginDenied
	case containsAny(message, entraExpiredCodes):
		return ErrLoginExpired
	case containsAny(message, entraSignInRequiredCodes):
		return fmt.Errorf("%w: Microsoft sign-in expired or was revoked", ErrSignInRequired)
	}
	return err
}

func containsAny(message string, codes []string) bool {
	for _, code := range codes {
		if strings.Contains(message, code) {
			return true
		}
	}
	return false
}
