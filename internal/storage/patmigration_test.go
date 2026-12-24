package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/fsutil"
	"github.com/jaforsgren/LGTMFaster/internal/pat"
)

const legacyPATsConfig = `{
  "pats": [
    {"ID": "pat-1", "Name": "GitHub PAT", "Token": "ghp_test", "Provider": "github", "Username": "user1", "IsActive": true},
    {"ID": "pat-2", "Name": "Azure PAT", "Token": "azure_test", "Provider": "azuredevops", "Username": "user2", "Organization": "org"}
  ],
  "active_pat": "pat-1",
  %s
  "repository_links": [{"ID": "link-1", "RepoFullName": "owner/repo", "LocalPath": "/src/repo"}],
  "settings": {"hide_old_other_prs": true}
}`

// legacyConfigDir writes config.json in a fresh config directory, with extra legacy choice keys.
func legacyConfigDir(t *testing.T, choice string) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv(ConfigDirEnv, dir)
	config := strings.Replace(legacyPATsConfig, "%s", choice, 1)
	if err := os.WriteFile(filepath.Join(dir, configFile), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func configKeys(t *testing.T, dir string) map[string]json.RawMessage {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, configFile))
	if err != nil {
		t.Fatal(err)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(data, &keys); err != nil {
		t.Fatal(err)
	}
	return keys
}

func assertNoLegacyPATKeys(t *testing.T, dir string) {
	t.Helper()
	keys := configKeys(t, dir)
	for _, key := range legacyPATKeys {
		if _, ok := keys[key]; ok {
			t.Errorf("config.json still has %q", key)
		}
	}
	if _, ok := keys["repository_links"]; !ok {
		t.Error("config.json lost its other keys")
	}
}

func TestMigration_MovesPATsOutOfConfigJSON(t *testing.T) {
	dir := legacyConfigDir(t, "")

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatal(err)
	}

	pats, _ := repo.ListAccounts()
	if len(pats) != 2 || pats[0].Token != "ghp_test" || pats[1].Token != "azure_test" || pats[1].Organization != "org" {
		t.Fatalf("PATs = %+v, want both tokens kept", pats)
	}
	if pats[0].Auth != domain.AuthMethodPAT || !pats[0].IsSelected || !pats[0].IsPrimary || pats[1].IsSelected {
		t.Errorf("PATs = %+v, want the active PAT of the old format selected and primary", pats)
	}
	assertNoLegacyPATKeys(t, dir)
	info, err := os.Stat(filepath.Join(dir, pat.FileName))
	if err != nil || info.Mode().Perm() != pat.StoreFilePerms {
		t.Errorf("pats.yaml = %v, %v; want %o", info, err, pat.StoreFilePerms)
	}
	links, _ := repo.ListRepositoryLinks()
	settings, _ := repo.GetSettings()
	if len(links) != 1 || !settings.HideOldOtherPRs {
		t.Errorf("links = %+v, settings = %+v; want the rest of the config kept", links, settings)
	}
}

func TestMigration_CarriesTheSelection(t *testing.T) {
	legacyConfigDir(t, `"selected_pats": ["pat-1", "pat-2", "gone"], "primary_pat": "pat-2",`)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatal(err)
	}

	selected, err := repo.GetSelectedAccounts()
	if len(selected) != 2 || err != nil || selected[1].ID != "pat-2" || !selected[1].IsPrimary {
		t.Errorf("selected = %+v (%v); want pat-1 and pat-2 with pat-2 primary", selected, err)
	}
}

func TestMigration_RunsOnce(t *testing.T) {
	dir := legacyConfigDir(t, "")
	if _, err := NewLocalRepository(); err != nil {
		t.Fatal(err)
	}
	patsPath := filepath.Join(dir, pat.FileName)
	before, _ := os.ReadFile(patsPath)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatal(err)
	}

	after, _ := os.ReadFile(patsPath)
	pats, _ := repo.ListAccounts()
	if string(before) != string(after) || len(pats) != 2 {
		t.Errorf("second start changed pats.yaml or lost PATs: %d PATs", len(pats))
	}
}

func TestMigration_FinishesAnInterruptedMoveKeepingPATsYAML(t *testing.T) {
	dir := legacyConfigDir(t, "")
	store := pat.New(filepath.Join(dir, pat.FileName), fsutil.WriteFileAtomic)
	store.Upsert(pat.Entry{ID: "pat-1", Name: "GitHub PAT", Token: "rotated", Provider: string(domain.ProviderGitHub)})
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatal(err)
	}

	first, _ := repo.GetAccount("pat-1")
	second, _ := repo.GetAccount("pat-2")
	if first == nil || first.Token != "rotated" || second == nil || second.Token != "azure_test" {
		t.Errorf("pat-1 = %+v, pat-2 = %+v; want pats.yaml's token kept and the missing PAT added", first, second)
	}
	assertNoLegacyPATKeys(t, dir)
}

func TestMigration_KeepsConfigJSONWhenPATsYAMLCannotBeWritten(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes to read-only directories")
	}
	dir := legacyConfigDir(t, "")
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o700) })

	if _, err := NewLocalRepository(); err == nil {
		t.Fatal("want the failed write reported")
	}

	keys := configKeys(t, dir)
	if !strings.Contains(string(keys["pats"]), "ghp_test") || !strings.Contains(string(keys["pats"]), "azure_test") {
		t.Errorf("config.json lost its tokens: %s", keys["pats"])
	}
}

func TestMigration_LeavesAConfigWithoutPATsAlone(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(ConfigDirEnv, dir)
	config := `{"settings": {"hide_old_other_prs": true}}`
	if err := os.WriteFile(filepath.Join(dir, configFile), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}

	store := pat.New(filepath.Join(dir, pat.FileName), fsutil.WriteFileAtomic)
	if err := migrateLegacyPATs(filepath.Join(dir, configFile), store); err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(filepath.Join(dir, configFile))
	if string(data) != config {
		t.Errorf("config.json = %s, want it untouched", data)
	}
	if _, err := os.Stat(filepath.Join(dir, pat.FileName)); !os.IsNotExist(err) {
		t.Error("pats.yaml written without PATs to migrate")
	}
}
