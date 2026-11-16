package auth

import (
	"testing"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

func TestResolveClientConfig_PrefersEnvironmentThenSettingsThenDefault(t *testing.T) {
	DefaultGitHubClientID, DefaultAzureClientID = "built-in-github", "built-in-azure"
	t.Cleanup(func() { DefaultGitHubClientID, DefaultAzureClientID = "", "" })
	t.Setenv(gitHubClientIDEnv, "env-github")
	t.Setenv(azureClientIDEnv, "")
	t.Setenv(azureTenantEnv, "")

	config := ResolveClientConfig(domain.Settings{GitHubClientID: "settings-github", AzureClientID: "settings-azure"})

	if config.GitHubClientID != "env-github" {
		t.Errorf("Expected the environment to win, got %q", config.GitHubClientID)
	}
	if config.AzureClientID != "settings-azure" {
		t.Errorf("Expected the settings over the built-in default, got %q", config.AzureClientID)
	}
	if config.AzureTenant != domain.DefaultAzureTenant {
		t.Errorf("Expected the default tenant, got %q", config.AzureTenant)
	}
}

func TestResolveClientConfig_FallsBackToTheBuiltInApplications(t *testing.T) {
	DefaultGitHubClientID = "built-in-github"
	t.Cleanup(func() { DefaultGitHubClientID = "" })
	t.Setenv(gitHubClientIDEnv, "")

	if config := ResolveClientConfig(domain.Settings{}); config.GitHubClientID != "built-in-github" {
		t.Errorf("Expected the built-in client ID, got %q", config.GitHubClientID)
	}
}

func TestClientConfigWithClientID_OverridesOnlyThatProvider(t *testing.T) {
	config := ClientConfig{GitHubClientID: "github", AzureClientID: "azure"}

	azure := config.WithClientID(domain.ProviderAzureDevOps, "flag-azure")
	github := config.WithClientID(domain.ProviderGitHub, "flag-github")

	if azure.AzureClientID != "flag-azure" || azure.GitHubClientID != "github" {
		t.Errorf("Expected only the Azure client ID to change, got %+v", azure)
	}
	if github.GitHubClientID != "flag-github" || github.AzureClientID != "azure" {
		t.Errorf("Expected only the GitHub client ID to change, got %+v", github)
	}
}
