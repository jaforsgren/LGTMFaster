package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
)

func TestNewLocalRepository(t *testing.T) {
	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	if repo == nil {
		t.Fatal("Repository is nil")
	}
}

func TestSaveAndLoadPAT(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	testPAT := domain.PAT{
		ID:       "test-id",
		Name:     "Test PAT",
		Token:    "ghp_test123",
		Provider: domain.ProviderGitHub,
		Username: "testuser",
		IsActive: false,
	}

	err = repo.SavePAT(testPAT)
	if err != nil {
		t.Fatalf("Failed to save PAT: %v", err)
	}

	pats, err := repo.ListPATs()
	if err != nil {
		t.Fatalf("Failed to list PATs: %v", err)
	}

	if len(pats) != 1 {
		t.Fatalf("Expected 1 PAT, got %d", len(pats))
	}

	if pats[0].Name != testPAT.Name {
		t.Errorf("Expected PAT name %s, got %s", testPAT.Name, pats[0].Name)
	}

	if pats[0].Token != testPAT.Token {
		t.Errorf("Expected PAT token %s, got %s", testPAT.Token, pats[0].Token)
	}
}

func TestUpdatePAT(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	originalPAT := domain.PAT{
		ID:       "test-id",
		Name:     "Original Name",
		Token:    "ghp_original",
		Provider: domain.ProviderGitHub,
		Username: "original",
		IsActive: false,
	}

	err = repo.SavePAT(originalPAT)
	if err != nil {
		t.Fatalf("Failed to save original PAT: %v", err)
	}

	updatedPAT := domain.PAT{
		ID:       "test-id",
		Name:     "Updated Name",
		Token:    "ghp_updated",
		Provider: domain.ProviderGitHub,
		Username: "updated",
		IsActive: false,
	}

	err = repo.SavePAT(updatedPAT)
	if err != nil {
		t.Fatalf("Failed to update PAT: %v", err)
	}

	pats, err := repo.ListPATs()
	if err != nil {
		t.Fatalf("Failed to list PATs: %v", err)
	}

	if len(pats) != 1 {
		t.Fatalf("Expected 1 PAT after update, got %d", len(pats))
	}

	if pats[0].Name != "Updated Name" {
		t.Errorf("Expected updated name 'Updated Name', got %s", pats[0].Name)
	}

	if pats[0].Token != "ghp_updated" {
		t.Errorf("Expected updated token 'ghp_updated', got %s", pats[0].Token)
	}

	if pats[0].Username != "updated" {
		t.Errorf("Expected updated username 'updated', got %s", pats[0].Username)
	}
}

func TestDeletePAT(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	testPAT := domain.PAT{
		ID:       "test-id",
		Name:     "Test PAT",
		Token:    "ghp_test123",
		Provider: domain.ProviderGitHub,
		Username: "testuser",
		IsActive: false,
	}

	err = repo.SavePAT(testPAT)
	if err != nil {
		t.Fatalf("Failed to save PAT: %v", err)
	}

	err = repo.DeletePAT("test-id")
	if err != nil {
		t.Fatalf("Failed to delete PAT: %v", err)
	}

	pats, err := repo.ListPATs()
	if err != nil {
		t.Fatalf("Failed to list PATs: %v", err)
	}

	if len(pats) != 0 {
		t.Fatalf("Expected 0 PATs after delete, got %d", len(pats))
	}
}

func TestSetActivePAT(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	testPAT := domain.PAT{
		ID:       "test-id",
		Name:     "Test PAT",
		Token:    "ghp_test123",
		Provider: domain.ProviderGitHub,
		Username: "testuser",
		IsActive: false,
	}

	err = repo.SavePAT(testPAT)
	if err != nil {
		t.Fatalf("Failed to save PAT: %v", err)
	}

	err = repo.SetActivePAT("test-id")
	if err != nil {
		t.Fatalf("Failed to set active PAT: %v", err)
	}

	activePAT, err := repo.GetActivePAT()
	if err != nil {
		t.Fatalf("Failed to get active PAT: %v", err)
	}

	if activePAT.ID != "test-id" {
		t.Errorf("Expected active PAT ID 'test-id', got %s", activePAT.ID)
	}

	if !activePAT.IsActive {
		t.Error("Expected PAT to be active, but IsActive is false")
	}
}

func TestConfigFilePath(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	expectedPath := filepath.Join(tmpDir, ".lgtmfaster", "config.json")
	if repo.configPath != expectedPath {
		t.Errorf("Expected config path %s, got %s", expectedPath, repo.configPath)
	}
}

func TestSaveAndListRepositoryLinks(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	link := domain.RepositoryLink{
		ID:           "link-1",
		RemoteURL:    "git@github.com:owner/repo.git",
		RepoFullName: "owner/repo",
		LocalPath:    "/home/user/projects/repo",
	}

	err = repo.SaveRepositoryLink(link)
	if err != nil {
		t.Fatalf("Failed to save repository link: %v", err)
	}

	links, err := repo.ListRepositoryLinks()
	if err != nil {
		t.Fatalf("Failed to list repository links: %v", err)
	}

	if len(links) != 1 {
		t.Fatalf("Expected 1 link, got %d", len(links))
	}

	if links[0].RepoFullName != link.RepoFullName {
		t.Errorf("Expected RepoFullName %s, got %s", link.RepoFullName, links[0].RepoFullName)
	}

	if links[0].LocalPath != link.LocalPath {
		t.Errorf("Expected LocalPath %s, got %s", link.LocalPath, links[0].LocalPath)
	}
}

func TestUpdateRepositoryLink(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	link := domain.RepositoryLink{
		ID:           "link-1",
		RemoteURL:    "git@github.com:owner/repo.git",
		RepoFullName: "owner/repo",
		LocalPath:    "/home/user/old-path",
	}

	err = repo.SaveRepositoryLink(link)
	if err != nil {
		t.Fatalf("Failed to save repository link: %v", err)
	}

	link.LocalPath = "/home/user/new-path"
	err = repo.SaveRepositoryLink(link)
	if err != nil {
		t.Fatalf("Failed to update repository link: %v", err)
	}

	links, err := repo.ListRepositoryLinks()
	if err != nil {
		t.Fatalf("Failed to list repository links: %v", err)
	}

	if len(links) != 1 {
		t.Fatalf("Expected 1 link, got %d", len(links))
	}

	if links[0].LocalPath != "/home/user/new-path" {
		t.Errorf("Expected updated LocalPath, got %s", links[0].LocalPath)
	}
}

func TestDeleteRepositoryLink(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	link := domain.RepositoryLink{
		ID:           "link-1",
		RemoteURL:    "git@github.com:owner/repo.git",
		RepoFullName: "owner/repo",
		LocalPath:    "/home/user/projects/repo",
	}

	err = repo.SaveRepositoryLink(link)
	if err != nil {
		t.Fatalf("Failed to save repository link: %v", err)
	}

	err = repo.DeleteRepositoryLink("link-1")
	if err != nil {
		t.Fatalf("Failed to delete repository link: %v", err)
	}

	links, err := repo.ListRepositoryLinks()
	if err != nil {
		t.Fatalf("Failed to list repository links: %v", err)
	}

	if len(links) != 0 {
		t.Errorf("Expected 0 links after deletion, got %d", len(links))
	}

	err = repo.DeleteRepositoryLink("non-existent")
	if err == nil {
		t.Error("Expected error when deleting non-existent link")
	}
}

func TestGetRepositoryLink(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	link := domain.RepositoryLink{
		ID:           "link-1",
		RemoteURL:    "git@github.com:owner/repo.git",
		RepoFullName: "owner/repo",
		LocalPath:    "/home/user/projects/repo",
	}

	err = repo.SaveRepositoryLink(link)
	if err != nil {
		t.Fatalf("Failed to save repository link: %v", err)
	}

	found, err := repo.GetRepositoryLink("link-1")
	if err != nil {
		t.Fatalf("Failed to get link by ID: %v", err)
	}

	if found == nil {
		t.Fatal("Expected to find link, got nil")
	}

	if found.RepoFullName != link.RepoFullName {
		t.Errorf("Expected RepoFullName %s, got %s", link.RepoFullName, found.RepoFullName)
	}

	_, err = repo.GetRepositoryLink("non-existent")
	if err == nil {
		t.Error("Expected error for non-existent link")
	}
}

func TestGetSettingsDefaultsWhenUnset(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	settings, err := repo.GetSettings()
	if err != nil {
		t.Fatalf("Failed to get settings: %v", err)
	}

	if settings.HideOldOtherPRs {
		t.Error("Expected HideOldOtherPRs to default to false")
	}

	if settings.HideOldOtherPRsDays != domain.DefaultHideOldOtherPRsDays {
		t.Errorf("Expected default HideOldOtherPRsDays %d, got %d", domain.DefaultHideOldOtherPRsDays, settings.HideOldOtherPRsDays)
	}
}

func TestSaveAndLoadSettings(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	err = repo.SaveSettings(domain.Settings{HideOldOtherPRs: true, HideOldOtherPRsDays: 14})
	if err != nil {
		t.Fatalf("Failed to save settings: %v", err)
	}

	settings, err := repo.GetSettings()
	if err != nil {
		t.Fatalf("Failed to get settings: %v", err)
	}

	if !settings.HideOldOtherPRs {
		t.Error("Expected HideOldOtherPRs to be true")
	}

	if settings.HideOldOtherPRsDays != 14 {
		t.Errorf("Expected HideOldOtherPRsDays 14, got %d", settings.HideOldOtherPRsDays)
	}
}

func TestReloadPicksUpExternalConfigChanges(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	if err := repo.SaveSettings(domain.Settings{HideOldOtherPRs: false, HideOldOtherPRsDays: 30}); err != nil {
		t.Fatalf("Failed to save settings: %v", err)
	}

	data, err := os.ReadFile(repo.ConfigPath())
	if err != nil {
		t.Fatalf("Failed to read config file: %v", err)
	}

	edited := strings.Replace(string(data), `"hide_old_other_prs": false`, `"hide_old_other_prs": true`, 1)
	if edited == string(data) {
		t.Fatal("Expected to find hide_old_other_prs field in config file")
	}

	if err := os.WriteFile(repo.ConfigPath(), []byte(edited), 0600); err != nil {
		t.Fatalf("Failed to write edited config file: %v", err)
	}

	if err := repo.Reload(); err != nil {
		t.Fatalf("Failed to reload config: %v", err)
	}

	settings, err := repo.GetSettings()
	if err != nil {
		t.Fatalf("Failed to get settings: %v", err)
	}

	if !settings.HideOldOtherPRs {
		t.Error("Expected reloaded HideOldOtherPRs to be true")
	}
}

func TestTogglePipelineFavoritePersists(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	isFavorite, err := repo.TogglePipelineFavorite("pipeline:pat:Proj:1")
	if err != nil || !isFavorite {
		t.Fatalf("Expected favorite added, got %v (err %v)", isFavorite, err)
	}

	reloaded, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to reload repository: %v", err)
	}
	favorites, _ := reloaded.ListPipelineFavorites()
	if len(favorites) != 1 || favorites[0] != "pipeline:pat:Proj:1" {
		t.Fatalf("Expected persisted favorite, got %v", favorites)
	}

	isFavorite, err = reloaded.TogglePipelineFavorite("pipeline:pat:Proj:1")
	if err != nil || isFavorite {
		t.Fatalf("Expected favorite removed, got %v (err %v)", isFavorite, err)
	}
	if favorites, _ := reloaded.ListPipelineFavorites(); len(favorites) != 0 {
		t.Errorf("Expected no favorites, got %v", favorites)
	}
}

func TestTogglePRFavoritePersists(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	const key = "pat/Proj/api#1"
	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	isFavorite, err := repo.TogglePRFavorite(key)
	if err != nil || !isFavorite {
		t.Fatalf("Expected favorite added, got %v (err %v)", isFavorite, err)
	}
	if pipelineFavorites, _ := repo.ListPipelineFavorites(); len(pipelineFavorites) != 0 {
		t.Errorf("Expected PR favorites kept apart from pipeline favorites, got %v", pipelineFavorites)
	}

	reloaded, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to reload repository: %v", err)
	}
	favorites, _ := reloaded.ListPRFavorites()
	if len(favorites) != 1 || favorites[0] != key {
		t.Fatalf("Expected persisted favorite, got %v", favorites)
	}

	isFavorite, err = reloaded.TogglePRFavorite(key)
	if err != nil || isFavorite {
		t.Fatalf("Expected favorite removed, got %v (err %v)", isFavorite, err)
	}
	if favorites, _ := reloaded.ListPRFavorites(); len(favorites) != 0 {
		t.Errorf("Expected no favorites, got %v", favorites)
	}
}

func TestSetPRColorPersistsAndNoneRemovesIt(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	const key = "pat/Proj/api#1"
	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}
	if err := repo.SetPRColor(key, domain.DefaultPRColors[0].Name); err != nil {
		t.Fatalf("Failed to set color: %v", err)
	}

	reloaded, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to reload repository: %v", err)
	}
	colors, _ := reloaded.ListPRColors()
	if colors[key] != domain.DefaultPRColors[0].Name {
		t.Fatalf("Expected persisted blue, got %v", colors)
	}

	if err := reloaded.SetPRColor(key, domain.NoPRColor); err != nil {
		t.Fatalf("Failed to remove color: %v", err)
	}
	if colors, _ := reloaded.ListPRColors(); len(colors) != 0 {
		t.Errorf("Expected no colors, got %v", colors)
	}
}

func TestMarkPipelineViewedAndSortModePersist(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	viewedAt := time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)
	if err := repo.MarkPipelineViewed("pipeline:pat:Proj:1", viewedAt); err != nil {
		t.Fatalf("Failed to mark viewed: %v", err)
	}
	if err := repo.MarkPRViewed("pat/Proj/api#4", viewedAt); err != nil {
		t.Fatalf("Failed to mark PR viewed: %v", err)
	}
	if err := repo.MarkPipelineRunViewed("run:pat:Proj:9", viewedAt); err != nil {
		t.Fatalf("Failed to mark run viewed: %v", err)
	}
	if err := repo.SaveSettings(domain.Settings{PipelineSortMode: domain.PipelineSortStatus}); err != nil {
		t.Fatalf("Failed to save settings: %v", err)
	}

	reloaded, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to reload repository: %v", err)
	}

	lastViewed, _ := reloaded.ListPipelineLastViewed()
	if !lastViewed["pipeline:pat:Proj:1"].Equal(viewedAt) {
		t.Errorf("Expected persisted view time, got %v", lastViewed)
	}
	prLastViewed, _ := reloaded.ListPRLastViewed()
	if len(prLastViewed) != 1 || !prLastViewed["pat/Proj/api#4"].Equal(viewedAt) {
		t.Errorf("Expected the PR view time kept apart from the pipelines', got %v", prLastViewed)
	}
	runLastViewed, _ := reloaded.ListPipelineRunLastViewed()
	if len(runLastViewed) != 1 || !runLastViewed["run:pat:Proj:9"].Equal(viewedAt) {
		t.Errorf("Expected the run view time kept apart from the pipelines', got %v", runLastViewed)
	}
	settings, _ := reloaded.GetSettings()
	if settings.PipelineSortMode != domain.PipelineSortStatus {
		t.Errorf("Expected persisted sort mode, got %s", settings.PipelineSortMode)
	}
}

func TestSaveAndLoadSession_SurvivesReload(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}
	session := domain.Session{PRListPaneOpen: true}
	session.SetView(domain.SessionViewPRInspect)
	session.SetPRKey("pat/owner/repo#42")
	if err := repo.SaveSession(session); err != nil {
		t.Fatalf("Failed to save session: %v", err)
	}

	reloaded, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to reload repository: %v", err)
	}
	got, err := reloaded.GetSession()
	if err != nil {
		t.Fatalf("Failed to get session: %v", err)
	}
	if got.CurrentView() != domain.SessionViewPRInspect || got.PRKey() != "pat/owner/repo#42" || !got.PRListPaneOpen {
		t.Errorf("expected %+v, got %+v", session, got)
	}
}

func TestLoad_WritesTheDefaultAutoRefreshIntervalToTheConfigFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	configDir := filepath.Join(home, ".lgtmfaster")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(configDir, "config.json")
	if err := os.WriteFile(configPath, []byte(`{"settings": {"HideOldOtherPRsDays": 7}}`), 0600); err != nil {
		t.Fatal(err)
	}

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	settings, _ := repo.GetSettings()
	if settings.AutoRefreshSeconds != domain.DefaultAutoRefreshSeconds || settings.AutoRefreshEnabled {
		t.Errorf("expected auto-refresh off with a %ds interval, got %+v", domain.DefaultAutoRefreshSeconds, settings)
	}
	if settings.HideOldOtherPRsDays != 7 {
		t.Errorf("expected the configured settings kept, got %+v", settings)
	}
	written, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, setting := range []string{`"auto_refresh_seconds": 15`, `"recent_branch_minutes": 60`, `"diff_exclusions": []`} {
		if !strings.Contains(string(written), setting) {
			t.Errorf("expected %s written to the config file, got %s", setting, written)
		}
	}
}

func TestLoad_KeepsTheConfiguredDiffExclusions(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	configDir := filepath.Join(home, ".lgtmfaster")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		t.Fatal(err)
	}
	config := `{"settings": {"DiffExclusions": ["tests/", "*.test.*"]}}`
	if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte(config), 0600); err != nil {
		t.Fatal(err)
	}

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	settings, _ := repo.GetSettings()
	if strings.Join(settings.DiffExclusions, ",") != "tests/,*.test.*" {
		t.Errorf("expected the configured exclusions, got %q", settings.DiffExclusions)
	}
}

func TestSave_KeepsASymlinkedConfigALinkAndOwnerOnly(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	target := filepath.Join(t.TempDir(), "dotfiles", "config.json")
	if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(`{"settings": {}}`), 0644); err != nil {
		t.Fatal(err)
	}
	configDir := filepath.Join(home, ".lgtmfaster")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(configDir, "config.json")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}
	if err := repo.SaveSettings(domain.Settings{HideOldOtherPRs: true}); err != nil {
		t.Fatalf("Failed to save settings: %v", err)
	}

	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("expected %s to remain a symlink", link)
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("expected the config owner-only, got %v", info.Mode().Perm())
	}
}
