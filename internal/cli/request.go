package cli

import (
	"errors"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
	"github.com/johanforsgren/lgtmfaster/internal/signin"
)

var (
	ErrLoginOptionWithoutLogin = errors.New("--clientId and --tenant need --login")
	ErrTenantNeedsAzure        = errors.New("--tenant only applies to --login azure")
)

// LoginRequest is a validated --login with its options.
type LoginRequest struct {
	Provider domain.ProviderType
	ClientID string
	TenantID string
}

// NewLoginRequest validates the --login, --clientId and --tenant flags. It returns false when no
// command-line sign-in was asked for.
func NewLoginRequest(provider, clientID, tenantID string) (LoginRequest, bool, error) {
	if provider == "" {
		if clientID != "" || tenantID != "" {
			return LoginRequest{}, false, ErrLoginOptionWithoutLogin
		}
		return LoginRequest{}, false, nil
	}
	providerType, err := signin.ParseProvider(provider)
	if err != nil {
		return LoginRequest{}, false, err
	}
	if tenantID != "" && providerType != domain.ProviderAzureDevOps {
		return LoginRequest{}, false, ErrTenantNeedsAzure
	}
	return LoginRequest{Provider: providerType, ClientID: clientID, TenantID: tenantID}, true, nil
}
