package domain

import (
	"testing"
	"time"
)

func TestSettingsWithDefaults_FillsOnlyMissingValues(t *testing.T) {
	got := Settings{AutoRefreshSeconds: 30}.WithDefaults()

	if got.AutoRefreshSeconds != 30 {
		t.Errorf("expected the configured interval kept, got %d", got.AutoRefreshSeconds)
	}
	if got.HideOldOtherPRsDays != DefaultHideOldOtherPRsDays {
		t.Errorf("expected the missing days defaulted, got %d", got.HideOldOtherPRsDays)
	}
}

func TestRecentBranchWindow_DefaultsTo60Minutes(t *testing.T) {
	if got := (Settings{}).RecentBranchWindow(); got != 60*time.Minute {
		t.Errorf("expected 60m, got %s", got)
	}
	if got := (Settings{RecentBranchMinutes: 15}).RecentBranchWindow(); got != 15*time.Minute {
		t.Errorf("expected the configured 15m, got %s", got)
	}
}

func TestNewsWindow_DefaultsTo24Hours(t *testing.T) {
	if got := (Settings{}).NewsWindow(); got != 24*time.Hour {
		t.Errorf("expected 24h, got %s", got)
	}
	if got := (Settings{NewsWindowHours: 72}).NewsWindow(); got != 72*time.Hour {
		t.Errorf("expected the configured 72h, got %s", got)
	}
}

func TestPipelineAutoRefreshInterval_DefaultsTo15Seconds(t *testing.T) {
	if got := (Settings{}).AutoRefreshInterval(); got != 15*time.Second {
		t.Errorf("expected 15s, got %s", got)
	}
	if got := (Settings{AutoRefreshSeconds: -3}).AutoRefreshInterval(); got != 15*time.Second {
		t.Errorf("expected an invalid interval to fall back to 15s, got %s", got)
	}
}

func TestPullRequestIsClosed_OnlyWhenMergedOrAbandoned(t *testing.T) {
	for status, closed := range map[PRStatus]bool{PRStatusOpen: false, "": false, PRStatusMerged: true, PRStatusClosed: true} {
		if got := (PullRequest{Status: status}).IsClosed(); got != closed {
			t.Errorf("status %q: expected closed %v, got %v", status, closed, got)
		}
	}
}

func TestSettingsWithDefaults_ListsNoDiffExclusionsUntilConfigured(t *testing.T) {
	if got := (Settings{}).WithDefaults().DiffExclusions; got == nil || len(got) != 0 {
		t.Errorf("expected an empty list, got %#v", got)
	}
	configured := []string{"tests/"}
	if got := (Settings{DiffExclusions: configured}).WithDefaults().DiffExclusions; len(got) != 1 || got[0] != "tests/" {
		t.Errorf("expected the configured exclusions kept, got %q", got)
	}
}

func TestSettingsWithDefaults_KeepsConfiguredPRColors(t *testing.T) {
	if got := (Settings{}).WithDefaults().PRColors; len(got) != len(DefaultPRColors) || got[0] != DefaultPRColors[0] {
		t.Errorf("expected the default palette, got %v", got)
	}
	configured := PRColorPalette{{Name: "pink", Color: "#ff00ff"}}
	if got := (Settings{PRColors: configured}).WithDefaults().PRColors; len(got) != 1 || got[0] != configured[0] {
		t.Errorf("expected the configured palette kept, got %v", got)
	}
}

func TestSettingsWithClientID_SetsOnlyThatProvider(t *testing.T) {
	settings := Settings{GitHubClientID: "github", AzureClientID: "azure"}

	azure := settings.WithClientID(ProviderAzureDevOps, "flag-azure")
	github := settings.WithClientID(ProviderGitHub, "flag-github")

	if azure.AzureClientID != "flag-azure" || azure.GitHubClientID != "github" {
		t.Errorf("Expected only the Azure client ID to change, got %+v", azure)
	}
	if github.GitHubClientID != "flag-github" || github.AzureClientID != "azure" {
		t.Errorf("Expected only the GitHub client ID to change, got %+v", github)
	}
}

func TestSettingsWithDefaults_LetsAnyWorkAccountSignInToAzure(t *testing.T) {
	if got := (Settings{}).WithDefaults().AzureTenant; got != DefaultAzureTenant {
		t.Errorf("Expected the default tenant %q, got %q", DefaultAzureTenant, got)
	}
}
