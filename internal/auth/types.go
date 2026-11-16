package auth

import (
	"context"
	"errors"
	"time"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

var (
	// ErrSignInRequired means only a new interactive sign-in can produce a token: the account has
	// no stored credentials, or the provider revoked or expired them.
	ErrSignInRequired = errors.New("sign-in required")
	// ErrCredentialsNotFound means the credential store holds nothing for the key.
	ErrCredentialsNotFound = errors.New("credentials not found")
	ErrLoginDenied         = errors.New("authorization was denied")
	ErrLoginExpired        = errors.New("the code expired before it was authorized")
	ErrClientIDMissing     = errors.New("OAuth client ID is not configured")
	ErrUnsupportedProvider = errors.New("unsupported provider")
)

// Token is an access token. A zero ExpiresAt means the provider did not say when it expires.
type Token struct {
	AccessToken string
	ExpiresAt   time.Time
}

// TokenSource hands out access tokens, refreshing them when the provider supports it. It returns
// an error wrapping ErrSignInRequired when only a new sign-in can produce one.
type TokenSource interface {
	Token(ctx context.Context) (Token, error)
}

// DeviceCode is what the user enters in the browser to authorize a device sign-in.
type DeviceCode struct {
	VerificationURL string
	UserCode        string
	ExpiresAt       time.Time
}

// Identity is the user a sign-in authenticated.
type Identity struct {
	Username    string
	DisplayName string
	// TenantID is the Microsoft Entra tenant; empty for GitHub.
	TenantID string
}

// Login is a device authorization in progress.
type Login interface {
	DeviceCode() DeviceCode
	// Wait polls until the user authorizes, the code expires, or ctx is cancelled. On success the
	// credentials are stored under the login's account ID.
	Wait(ctx context.Context) (Identity, error)
}

// LoginOptions tune a sign-in. TenantID only applies to Azure DevOps; empty uses the configured
// default tenant.
type LoginOptions struct {
	TenantID string
}

// Authenticator signs accounts in at one provider and hands out their tokens.
type Authenticator interface {
	Provider() domain.ProviderType
	StartLogin(ctx context.Context, accountID string, options LoginOptions) (Login, error)
	TokenSource(account domain.Account) TokenSource
}

// CredentialStore keeps each account's credentials under its own key. Load returns an error
// wrapping ErrCredentialsNotFound when there is nothing stored.
type CredentialStore interface {
	Load(key string) ([]byte, error)
	Save(key string, data []byte) error
	Delete(key string) error
}
