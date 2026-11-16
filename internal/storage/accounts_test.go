package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

const legacyToken = "ghp_legacySecretToken123"

// newTestRepository points HOME at a temp dir, so the repository reads and writes its own config.
func newTestRepository(t *testing.T) *LocalRepository {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}
	return repo
}

func testAccount(id string, provider domain.ProviderType) domain.Account {
	return domain.Account{ID: id, Name: id, Provider: provider, Username: id + "-user"}
}

func saveAccounts(t *testing.T, repo *LocalRepository, accounts ...domain.Account) {
	t.Helper()
	for _, account := range accounts {
		if err := repo.SaveAccount(account); err != nil {
			t.Fatalf("Failed to save account %s: %v", account.ID, err)
		}
	}
}

func TestSaveAccount_FirstAccountIsSelectedAndPrimary(t *testing.T) {
	repo := newTestRepository(t)
	saveAccounts(t, repo, testAccount("first", domain.ProviderGitHub))

	account, err := repo.GetAccount("first")
	if err != nil {
		t.Fatalf("GetAccount failed: %v", err)
	}
	if !account.IsSelected || !account.IsPrimary {
		t.Errorf("Expected the first account to be selected and primary, got %+v", account)
	}
}

func TestSaveAccount_LaterAccountsAreSelectedButNotPrimary(t *testing.T) {
	repo := newTestRepository(t)
	saveAccounts(t, repo, testAccount("first", domain.ProviderGitHub), testAccount("second", domain.ProviderGitHub))

	second, err := repo.GetAccount("second")
	if err != nil {
		t.Fatalf("GetAccount failed: %v", err)
	}
	if !second.IsSelected || second.IsPrimary {
		t.Errorf("Expected the second account selected but not primary, got %+v", second)
	}
}

func TestSaveAccount_UpdateKeepsSelection(t *testing.T) {
	repo := newTestRepository(t)
	account := testAccount("first", domain.ProviderAzureDevOps)
	saveAccounts(t, repo, account)

	account.Name = "renamed"
	saveAccounts(t, repo, account)

	accounts, _ := repo.ListAccounts()
	if len(accounts) != 1 || accounts[0].Name != "renamed" || !accounts[0].IsPrimary {
		t.Errorf("Expected one renamed primary account, got %+v", accounts)
	}
}

func TestAccounts_SameProviderStayIndependent(t *testing.T) {
	repo := newTestRepository(t)
	work := testAccount("work", domain.ProviderAzureDevOps)
	work.Organization = "contoso"
	client := testAccount("client", domain.ProviderAzureDevOps)
	client.Organization = "fabrikam"
	saveAccounts(t, repo, work, client)

	if err := repo.DeleteAccount("work"); err != nil {
		t.Fatalf("DeleteAccount failed: %v", err)
	}

	remaining, _ := repo.ListAccounts()
	if len(remaining) != 1 || remaining[0].Organization != "fabrikam" {
		t.Fatalf("Expected only the fabrikam account left, got %+v", remaining)
	}
	if !remaining[0].IsPrimary {
		t.Error("Expected the remaining account to become primary")
	}
}

func TestToggleAccountSelection_MovesPrimaryToNextSelected(t *testing.T) {
	repo := newTestRepository(t)
	saveAccounts(t, repo, testAccount("a", domain.ProviderGitHub), testAccount("b", domain.ProviderAzureDevOps))

	if err := repo.ToggleAccountSelection("a"); err != nil {
		t.Fatalf("ToggleAccountSelection failed: %v", err)
	}

	selected, _ := repo.GetSelectedAccounts()
	if len(selected) != 1 || selected[0].ID != "b" || !selected[0].IsPrimary {
		t.Errorf("Expected b as the only selected and primary account, got %+v", selected)
	}

	if err := repo.ToggleAccountSelection("a"); err != nil {
		t.Fatalf("ToggleAccountSelection failed: %v", err)
	}
	a, _ := repo.GetAccount("a")
	if !a.IsSelected || a.IsPrimary {
		t.Errorf("Expected a selected again without taking over primary, got %+v", a)
	}
}

func TestToggleAccountSelection_CannotDeselectTheLastAccount(t *testing.T) {
	repo := newTestRepository(t)
	saveAccounts(t, repo, testAccount("only", domain.ProviderGitHub))

	if err := repo.ToggleAccountSelection("only"); err == nil {
		t.Fatal("Expected an error deselecting the last account")
	}
}

func TestToggleAccountSelection_UnknownAccount(t *testing.T) {
	repo := newTestRepository(t)
	if err := repo.ToggleAccountSelection("missing"); err == nil {
		t.Fatal("Expected an error for an unknown account")
	}
}

func TestDeleteAccount_LastAccountLeavesNoSelection(t *testing.T) {
	repo := newTestRepository(t)
	saveAccounts(t, repo, testAccount("only", domain.ProviderGitHub))

	if err := repo.DeleteAccount("only"); err != nil {
		t.Fatalf("DeleteAccount failed: %v", err)
	}

	accounts, _ := repo.ListAccounts()
	selected, _ := repo.GetSelectedAccounts()
	if len(accounts) != 0 || len(selected) != 0 {
		t.Errorf("Expected no accounts left, got %+v / %+v", accounts, selected)
	}
}

func TestDeleteAccount_UnknownAccount(t *testing.T) {
	repo := newTestRepository(t)
	if err := repo.DeleteAccount("missing"); err == nil {
		t.Fatal("Expected an error for an unknown account")
	}
}

func TestAccounts_PersistAcrossReload(t *testing.T) {
	repo := newTestRepository(t)
	saveAccounts(t, repo, testAccount("a", domain.ProviderGitHub), testAccount("b", domain.ProviderAzureDevOps))

	reloaded, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to reload repository: %v", err)
	}
	accounts, _ := reloaded.ListAccounts()
	if len(accounts) != 2 || !accounts[0].IsPrimary || !accounts[1].IsSelected {
		t.Errorf("Expected both accounts back with their selection, got %+v", accounts)
	}
}

const legacyConfig = `{
  "pats": [{"ID": "old", "Name": "Old PAT", "Token": "` + legacyToken + `", "Provider": "github", "Username": "octo"}],
  "active_pat": "old",
  "selected_pats": ["old"],
  "primary_pat": "old",
  "repository_links": [{"ID": "link", "RepoFullName": "owner/repo", "LocalPath": "/src/repo"}],
  "pipeline_favorites": ["pipeline:old:Proj:1"],
  "settings": {"HideOldOtherPRs": true, "HideOldOtherPRsDays": 7, "TopBarHidden": true},
  "session": {"View": "pr_list", "PRKey": "old/owner/repo#1"}
}`

func writeLegacyConfig(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	configDir := filepath.Join(home, ".lgtmfaster")
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatalf("Failed to create config dir: %v", err)
	}
	configPath := filepath.Join(configDir, "config.json")
	if err := os.WriteFile(configPath, []byte(legacyConfig), 0o600); err != nil {
		t.Fatalf("Failed to write legacy config: %v", err)
	}
	return configPath
}

func TestLegacyConfig_DropsPATsAndKeepsEverythingElse(t *testing.T) {
	configPath := writeLegacyConfig(t)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to load legacy config: %v", err)
	}

	if !repo.RemovedLegacyCredentials() {
		t.Error("Expected the repository to report the removed personal access tokens")
	}
	if accounts, _ := repo.ListAccounts(); len(accounts) != 0 {
		t.Errorf("Expected no accounts imported from PATs, got %+v", accounts)
	}

	links, _ := repo.ListRepositoryLinks()
	if len(links) != 1 || links[0].LocalPath != "/src/repo" {
		t.Errorf("Expected the repository link kept, got %+v", links)
	}
	favorites, _ := repo.ListPipelineFavorites()
	if len(favorites) != 1 {
		t.Errorf("Expected the pipeline favorite kept, got %+v", favorites)
	}
	settings, _ := repo.GetSettings()
	if !settings.HideOldOtherPRs || settings.HideOldOtherPRsDays != 7 || !settings.TopBarHidden {
		t.Errorf("Expected the settings kept, got %+v", settings)
	}
	session, _ := repo.GetSession()
	if session.View != domain.SessionViewPRList {
		t.Errorf("Expected the session kept, got %+v", session)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read migrated config: %v", err)
	}
	for _, key := range legacyCredentialKeys {
		if strings.Contains(string(data), `"`+key+`"`) {
			t.Errorf("Expected %q removed from the migrated config", key)
		}
	}
	if strings.Contains(string(data), legacyToken) {
		t.Error("Expected the legacy token removed from the migrated config")
	}
}

func TestLegacyConfig_ReportedOnlyOnTheLoadThatRemovedIt(t *testing.T) {
	writeLegacyConfig(t)
	if _, err := NewLocalRepository(); err != nil {
		t.Fatalf("Failed to load legacy config: %v", err)
	}

	reloaded, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to reload config: %v", err)
	}
	if reloaded.RemovedLegacyCredentials() {
		t.Error("Expected the migrated config not to report legacy credentials again")
	}
}

func TestSavedConfig_HoldsNoCredentials(t *testing.T) {
	repo := newTestRepository(t)
	saveAccounts(t, repo, testAccount("a", domain.ProviderGitHub), testAccount("b", domain.ProviderAzureDevOps))

	data, err := os.ReadFile(repo.ConfigPath())
	if err != nil {
		t.Fatalf("Failed to read config: %v", err)
	}
	if strings.Contains(strings.ToLower(string(data)), "token") {
		t.Errorf("Expected no token fields in config.json, got:\n%s", data)
	}
}

func TestLegacyConfig_FavoritesFollowTheAccountWhenItSignsInAgain(t *testing.T) {
	writeLegacyConfig(t)
	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to load legacy config: %v", err)
	}

	saveAccounts(t, repo, domain.Account{ID: "new-id", Name: "octo", Provider: domain.ProviderGitHub, Username: "OCTO"})

	favorites, _ := repo.ListPipelineFavorites()
	if len(favorites) != 1 || favorites[0] != "pipeline:new-id:Proj:1" {
		t.Errorf("Expected the favorite moved to the new account, got %v", favorites)
	}

	data, _ := os.ReadFile(repo.ConfigPath())
	if strings.Contains(string(data), "legacy_accounts") {
		t.Error("Expected the matched legacy entry forgotten")
	}
}

func TestLegacyConfig_KeepsOnlyIdentifyingFieldsOfTheTokens(t *testing.T) {
	configPath := writeLegacyConfig(t)
	if _, err := NewLocalRepository(); err != nil {
		t.Fatalf("Failed to load legacy config: %v", err)
	}

	data, _ := os.ReadFile(configPath)
	if !strings.Contains(string(data), `"legacy_accounts"`) || strings.Contains(string(data), legacyToken) {
		t.Errorf("Expected the legacy account identified without its token, got:\n%s", data)
	}
}

func TestLegacyConfig_OtherAccountsLeaveFavoritesAlone(t *testing.T) {
	writeLegacyConfig(t)
	repo, _ := NewLocalRepository()

	saveAccounts(t, repo, domain.Account{ID: "new-id", Name: "other", Provider: domain.ProviderGitHub, Username: "someone-else"})

	favorites, _ := repo.ListPipelineFavorites()
	if len(favorites) != 1 || favorites[0] != "pipeline:old:Proj:1" {
		t.Errorf("Expected the favorite untouched, got %v", favorites)
	}
}
