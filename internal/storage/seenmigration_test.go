package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jaforsgren/LGTMFaster/internal/seen"
)

const legacySeenConfig = `{
  "pats": [],
  "pr_favorites": ["pat/Proj/api#4"],
  "pipeline_last_viewed": {"pipeline:pat:Proj:1": "2026-11-11T12:00:00Z"},
  "pipeline_run_last_viewed": {"run:pat:Proj:9": "2026-11-12T12:00:00Z"},
  "pr_last_viewed": {"pat/Proj/api#4": "2026-11-13T12:00:00Z"}
}`

func writeLegacySeenConfig(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv(ConfigDirEnv, dir)
	path := filepath.Join(dir, configFile)
	if err := os.WriteFile(path, []byte(legacySeenConfig), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestNewLocalRepository_MovesViewTimesToSeen(t *testing.T) {
	dir := writeLegacySeenConfig(t)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatal(err)
	}

	checks := []struct {
		name string
		list func() (map[string]time.Time, error)
		key  string
		want time.Time
	}{
		{"pipeline", repo.ListPipelineLastViewed, "pipeline:pat:Proj:1", time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)},
		{"run", repo.ListPipelineRunLastViewed, "run:pat:Proj:9", time.Date(2026, 11, 12, 12, 0, 0, 0, time.UTC)},
		{"pull request", repo.ListPRLastViewed, "pat/Proj/api#4", time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC)},
	}
	for _, check := range checks {
		viewTimes, err := check.list()
		if err != nil || len(viewTimes) != 1 || !viewTimes[check.key].Equal(check.want) {
			t.Errorf("%s view times = %v, %v; want %s at %v", check.name, viewTimes, err, check.key, check.want)
		}
	}

	data, err := os.ReadFile(filepath.Join(dir, configFile))
	if err != nil {
		t.Fatal(err)
	}
	var config map[string]json.RawMessage
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	for legacyKey := range legacySeenKeys {
		if _, kept := config[legacyKey]; kept {
			t.Errorf("config.json kept %s:\n%s", legacyKey, data)
		}
	}
	if favorites, _ := repo.ListPRFavorites(); len(favorites) != 1 {
		t.Errorf("favorites = %v, want the other config kept", favorites)
	}

	stored, err := seen.Load(filepath.Join(dir, seen.FileName))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := stored.Get(seen.Key(seenKindPR, "pat/Proj/api#4")); !ok {
		t.Error("seen.json lacks the migrated pull request")
	}
}

func TestNewLocalRepository_KeepsSeenTimesOverLegacyOnes(t *testing.T) {
	dir := writeLegacySeenConfig(t)
	newer := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	store := seen.New(filepath.Join(dir, seen.FileName))
	store.Set(seen.Key(seenKindPR, "pat/Proj/api#4"), seen.Mark{At: newer})
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatal(err)
	}
	if viewTimes, _ := repo.ListPRLastViewed(); !viewTimes["pat/Proj/api#4"].Equal(newer) {
		t.Errorf("PR view time = %v, want seen.json's %v", viewTimes["pat/Proj/api#4"], newer)
	}
}

func TestNewLocalRepository_MigratesViewTimesOnce(t *testing.T) {
	dir := writeLegacySeenConfig(t)
	if _, err := NewLocalRepository(); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(dir, configFile)
	before, err := os.Stat(configPath)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := NewLocalRepository(); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !after.ModTime().Equal(before.ModTime()) {
		t.Error("a second start rewrote config.json")
	}
}
