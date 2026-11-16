package auth

import (
	"os"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

// The OAuth applications built into release binaries, injected with -ldflags -X. They are public
// client IDs, not secrets: both providers' device flows run without a client secret.
var (
	DefaultGitHubClientID string
	DefaultAzureClientID  string
)

const (
	gitHubClientIDEnv = "LGTMFASTER_GITHUB_CLIENT_ID"
	azureClientIDEnv  = "LGTMFASTER_AZURE_CLIENT_ID"
	azureTenantEnv    = "LGTMFASTER_AZURE_TENANT"
)

// ClientConfig names the OAuth applications to sign in with.
type ClientConfig struct {
	GitHubClientID string
	AzureClientID  string
	AzureTenant    string
}

// ResolveClientConfig picks each value from the environment, then the settings, then the
// built-in default.
func ResolveClientConfig(settings domain.Settings) ClientConfig {
	settings = settings.WithDefaults()
	return ClientConfig{
		GitHubClientID: firstNonEmpty(os.Getenv(gitHubClientIDEnv), settings.GitHubClientID, DefaultGitHubClientID),
		AzureClientID:  firstNonEmpty(os.Getenv(azureClientIDEnv), settings.AzureClientID, DefaultAzureClientID),
		AzureTenant:    firstNonEmpty(os.Getenv(azureTenantEnv), settings.AzureTenant),
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

// WithClientID signs in to provider with clientID instead, as the --clientId flag asks.
func (c ClientConfig) WithClientID(provider domain.ProviderType, clientID string) ClientConfig {
	switch provider {
	case domain.ProviderGitHub:
		c.GitHubClientID = clientID
	case domain.ProviderAzureDevOps:
		c.AzureClientID = clientID
	}
	return c
}
