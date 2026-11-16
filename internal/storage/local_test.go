package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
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

func TestGetRepositoryLinkByRepoFullName(t *testing.T) {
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

	found, err := repo.GetRepositoryLinkByRepoFullName("owner/repo")
	if err != nil {
		t.Fatalf("Failed to get link by repo name: %v", err)
	}

	if found == nil {
		t.Fatal("Expected to find link, got nil")
	}

	if found.ID != link.ID {
		t.Errorf("Expected ID %s, got %s", link.ID, found.ID)
	}

	notFound, err := repo.GetRepositoryLinkByRepoFullName("other/repo")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if notFound != nil {
		t.Error("Expected nil for non-existent repo, got link")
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

	edited := strings.Replace(string(data), `"HideOldOtherPRs": false`, `"HideOldOtherPRs": true`, 1)
	if edited == string(data) {
		t.Fatal("Expected to find HideOldOtherPRs field in config file")
	}

	if err := os.WriteFile(repo.ConfigPath(), []byte(edited), 0o600); err != nil {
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

	isFavorite, err := repo.TogglePipelineFavorite("pipeline:account:Proj:1")
	if err != nil || !isFavorite {
		t.Fatalf("Expected favorite added, got %v (err %v)", isFavorite, err)
	}

	reloaded, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to reload repository: %v", err)
	}
	favorites, _ := reloaded.ListPipelineFavorites()
	if len(favorites) != 1 || favorites[0] != "pipeline:account:Proj:1" {
		t.Fatalf("Expected persisted favorite, got %v", favorites)
	}

	isFavorite, err = reloaded.TogglePipelineFavorite("pipeline:account:Proj:1")
	if err != nil || isFavorite {
		t.Fatalf("Expected favorite removed, got %v (err %v)", isFavorite, err)
	}
	if favorites, _ := reloaded.ListPipelineFavorites(); len(favorites) != 0 {
		t.Errorf("Expected no favorites, got %v", favorites)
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
	if err := repo.MarkPipelineViewed("pipeline:account:Proj:1", viewedAt); err != nil {
		t.Fatalf("Failed to mark viewed: %v", err)
	}
	if err := repo.SaveSettings(domain.Settings{PipelineSortMode: domain.PipelineSortStatus}); err != nil {
		t.Fatalf("Failed to save settings: %v", err)
	}

	reloaded, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to reload repository: %v", err)
	}

	lastViewed, _ := reloaded.ListPipelineLastViewed()
	if !lastViewed["pipeline:account:Proj:1"].Equal(viewedAt) {
		t.Errorf("Expected persisted view time, got %v", lastViewed)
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
	session := domain.Session{
		View:           domain.SessionViewPRInspect,
		PRKey:          "account/owner/repo#42",
		PRListPaneOpen: true,
	}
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
	if got != session {
		t.Errorf("expected %+v, got %+v", session, got)
	}
}

func TestLoad_WritesTheDefaultAutoRefreshIntervalToTheConfigFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	configDir := filepath.Join(home, ".lgtmfaster")
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(configDir, "config.json")
	if err := os.WriteFile(configPath, []byte(`{"settings": {"HideOldOtherPRsDays": 7}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	settings, _ := repo.GetSettings()
	if settings.PipelineAutoRefreshSeconds != domain.DefaultPipelineAutoRefreshSeconds || settings.PipelineAutoRefreshEnabled {
		t.Errorf("expected auto-refresh off with a %ds interval, got %+v", domain.DefaultPipelineAutoRefreshSeconds, settings)
	}
	if settings.HideOldOtherPRsDays != 7 {
		t.Errorf("expected the configured settings kept, got %+v", settings)
	}
	written, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, setting := range []string{`"PipelineAutoRefreshSeconds": 15`, `"RecentBranchMinutes": 60`} {
		if !strings.Contains(string(written), setting) {
			t.Errorf("expected %s written to the config file, got %s", setting, written)
		}
	}
}
