package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"
)

const (
	gitHubUserURL = "https://api.github.com/user"
	// gitHubRepoScope covers reading and writing pull requests, reviews, branches, issues, commit
	// statuses and checks in private repositories. GitHub Apps ignore scopes and use the app's
	// permissions instead.
	gitHubRepoScope = "repo"
	// gitHubOrgScope lets pull requests of organizations the user belongs to be listed.
	gitHubOrgScope = "read:org"
	gitHubAccept   = "application/vnd.github+json"
)

// OAuth error codes GitHub's token endpoint returns while polling or refreshing.
const (
	gitHubErrAccessDenied       = "access_denied"
	gitHubErrExpiredToken       = "expired_token"
	gitHubErrDeviceFlowDisabled = "device_flow_disabled"
	gitHubErrBadRefreshToken    = "bad_refresh_token"
	gitHubErrIncorrectClient    = "incorrect_client_credentials"
)

// GitHubAuthenticator signs in with the OAuth device flow. OAuth App tokens do not expire; GitHub
// App and opted-in OAuth App tokens expire after eight hours and come with a refresh token, which
// rotates on every refresh, so the refreshed pair is stored again.
type GitHubAuthenticator struct {
	config     oauth2.Config
	store      CredentialStore
	httpClient *http.Client
	userURL    string
}

func NewGitHubAuthenticator(clientID string, store CredentialStore) *GitHubAuthenticator {
	endpoint := endpoints.GitHub
	endpoint.AuthStyle = oauth2.AuthStyleInParams
	return &GitHubAuthenticator{
		config: oauth2.Config{
			ClientID: clientID,
			Endpoint: endpoint,
			Scopes:   []string{gitHubRepoScope, gitHubOrgScope},
		},
		store:      store,
		httpClient: http.DefaultClient,
		userURL:    gitHubUserURL,
	}
}

func (a *GitHubAuthenticator) Provider() domain.ProviderType {
	return domain.ProviderGitHub
}

func (a *GitHubAuthenticator) StartLogin(ctx context.Context, accountID string, _ LoginOptions) (Login, error) {
	if a.config.ClientID == "" {
		return nil, fmt.Errorf("%w for GitHub sign-in (set %s or GitHubClientID in settings)", ErrClientIDMissing, gitHubClientIDEnv)
	}
	response, err := a.config.DeviceAuth(a.clientContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("failed to start the GitHub sign-in: %w", describeGitHubError(err))
	}
	return &gitHubLogin{authenticator: a, accountID: accountID, response: response}, nil
}

func (a *GitHubAuthenticator) TokenSource(account domain.Account) TokenSource {
	return &gitHubTokenSource{authenticator: a, accountID: account.ID}
}

func (a *GitHubAuthenticator) clientContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, oauth2.HTTPClient, a.httpClient)
}

func (a *GitHubAuthenticator) saveToken(accountID string, token *oauth2.Token) error {
	data, err := json.Marshal(token)
	if err != nil {
		return fmt.Errorf("failed to encode GitHub credentials: %w", err)
	}
	return a.store.Save(accountID, data)
}

func (a *GitHubAuthenticator) loadToken(accountID string) (*oauth2.Token, error) {
	data, err := a.store.Load(accountID)
	if errors.Is(err, ErrCredentialsNotFound) {
		return nil, fmt.Errorf("%w: %w", ErrSignInRequired, err)
	}
	if err != nil {
		return nil, err
	}
	var token oauth2.Token
	if err := json.Unmarshal(data, &token); err != nil || token.AccessToken == "" {
		return nil, fmt.Errorf("%w: stored GitHub credentials are unreadable", ErrSignInRequired)
	}
	return &token, nil
}

func (a *GitHubAuthenticator) fetchIdentity(ctx context.Context, accessToken string) (Identity, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.userURL, nil)
	if err != nil {
		return Identity{}, err
	}
	req.Header.Set(authorizationHeader, bearerPrefix+accessToken)
	req.Header.Set("Accept", gitHubAccept)

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return Identity{}, fmt.Errorf("failed to read the signed-in GitHub user: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return Identity{}, fmt.Errorf("reading the signed-in GitHub user returned %s", resp.Status)
	}

	var user struct {
		Login string `json:"login"`
		Name  string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return Identity{}, fmt.Errorf("failed to decode the signed-in GitHub user: %w", err)
	}
	return Identity{Username: user.Login, DisplayName: user.Name}, nil
}

type gitHubLogin struct {
	authenticator *GitHubAuthenticator
	accountID     string
	response      *oauth2.DeviceAuthResponse
}

func (l *gitHubLogin) DeviceCode() DeviceCode {
	return DeviceCode{
		VerificationURL: l.response.VerificationURI,
		UserCode:        l.response.UserCode,
		ExpiresAt:       l.response.Expiry,
	}
}

func (l *gitHubLogin) Wait(ctx context.Context) (Identity, error) {
	a := l.authenticator
	token, err := a.config.DeviceAccessToken(a.clientContext(ctx), l.response)
	if err != nil {
		if ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
			return Identity{}, ErrLoginExpired
		}
		return Identity{}, describeGitHubError(err)
	}

	identity, err := a.fetchIdentity(ctx, token.AccessToken)
	if err != nil {
		return Identity{}, err
	}
	if err := a.saveToken(l.accountID, token); err != nil {
		return Identity{}, err
	}
	return identity, nil
}

type gitHubTokenSource struct {
	authenticator *GitHubAuthenticator
	accountID     string
	mu            sync.Mutex
}

func (s *gitHubTokenSource) Token(ctx context.Context) (Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	a := s.authenticator
	stored, err := a.loadToken(s.accountID)
	if err != nil {
		return Token{}, err
	}
	if stored.Valid() {
		return Token{AccessToken: stored.AccessToken, ExpiresAt: stored.Expiry}, nil
	}
	if stored.RefreshToken == "" {
		return Token{}, fmt.Errorf("%w: GitHub token expired", ErrSignInRequired)
	}

	refreshed, err := a.config.TokenSource(a.clientContext(ctx), stored).Token()
	if err != nil {
		return Token{}, describeGitHubError(err)
	}
	if err := a.saveToken(s.accountID, refreshed); err != nil {
		return Token{}, err
	}
	return Token{AccessToken: refreshed.AccessToken, ExpiresAt: refreshed.Expiry}, nil
}

// describeGitHubError turns GitHub's OAuth error codes into errors the UI can act on.
func describeGitHubError(err error) error {
	var retrieveErr *oauth2.RetrieveError
	if !errors.As(err, &retrieveErr) || retrieveErr.ErrorCode == "" {
		return err
	}
	switch retrieveErr.ErrorCode {
	case gitHubErrAccessDenied:
		return ErrLoginDenied
	case gitHubErrExpiredToken:
		return ErrLoginExpired
	case gitHubErrBadRefreshToken:
		return fmt.Errorf("%w: GitHub refresh token was revoked or expired", ErrSignInRequired)
	case gitHubErrDeviceFlowDisabled:
		return errors.New("device flow is not enabled for this GitHub OAuth application")
	case gitHubErrIncorrectClient:
		return errors.New("the configured GitHub client ID is not valid")
	}
	return fmt.Errorf("GitHub sign-in failed: %s", retrieveErr.ErrorCode)
}
