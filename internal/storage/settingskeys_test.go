package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigDir_EnvOverridesHome(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(ConfigDirEnv, dir)
	got, err := ConfigDir()
	if err != nil || got != dir {
		t.Fatalf("ConfigDir() = %q, %v; want %q", got, err, dir)
	}

	t.Setenv(ConfigDirEnv, "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	if got, _ := ConfigDir(); got != filepath.Join(home, configDir) {
		t.Errorf("ConfigDir() = %q, want under HOME", got)
	}
}

func TestNewLocalRepository_MigratesLegacySettingsKeys(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(ConfigDirEnv, dir)
	legacy := `{"pats":[],"settings":{"HideOldOtherPRs":true,"PipelineAutoRefreshEnabled":true,"PipelineAutoRefreshSeconds":30,"NewsWindowHours":12}}`
	path := filepath.Join(dir, configFile)
	if err := os.WriteFile(path, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatal(err)
	}
	settings, err := repo.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if !settings.HideOldOtherPRs || !settings.AutoRefreshEnabled || settings.AutoRefreshSeconds != 30 || settings.NewsWindowHours != 12 {
		t.Errorf("legacy values lost: %+v", settings)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"hide_old_other_prs": true`, `"auto_refresh_enabled": true`, `"auto_refresh_seconds": 30`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("rewritten config lacks %s:\n%s", want, data)
		}
	}
	if strings.Contains(string(data), "PipelineAutoRefresh") || strings.Contains(string(data), "HideOldOtherPRs\"") {
		t.Errorf("legacy keys kept:\n%s", data)
	}
}

func TestMigrateSettingsKeys_KeepsANewKeyOverItsLegacyOne(t *testing.T) {
	data, migrated, err := migrateSettingsKeys([]byte(`{"settings":{"TopBarHidden":true,"top_bar_hidden":false}}`))
	if err != nil || !migrated {
		t.Fatalf("migrated = %v, err = %v", migrated, err)
	}
	if !strings.Contains(string(data), `"top_bar_hidden":false`) || strings.Contains(string(data), "TopBarHidden") {
		t.Errorf("got %s", data)
	}
	if _, migrated, _ := migrateSettingsKeys([]byte(`{"settings":{"top_bar_hidden":true}}`)); migrated {
		t.Error("a current config was migrated")
	}
}

func TestNewLocalRepository_MovesPRColorsToColors(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(ConfigDirEnv, dir)
	legacy := `{"pats":[],"pr_colors":{"pr-1":"pink"},"settings":{"pr_colors":[{"name":"pink","color":"#ff00ff"}]}}`
	path := filepath.Join(dir, configFile)
	if err := os.WriteFile(path, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatal(err)
	}
	settings, err := repo.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if len(settings.PRColors) != 1 || settings.PRColors[0].Name != "pink" {
		t.Errorf("colour presets = %v, want the legacy pink preset", settings.PRColors)
	}
	colors, err := repo.ListPRColors()
	if err != nil || colors["pr-1"] != "pink" {
		t.Errorf("PR colours = %v, %v; want pr-1 kept pink", colors, err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Settings map[string]json.RawMessage `json:"settings"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	if _, ok := config.Settings["colors"]; !ok {
		t.Errorf("rewritten settings lack colors:\n%s", data)
	}
	if _, ok := config.Settings["pr_colors"]; ok {
		t.Errorf("rewritten settings kept pr_colors:\n%s", data)
	}
}

func TestNewLocalRepository_MigratesTheOAuthBranchSettingsKeys(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(ConfigDirEnv, dir)
	legacy := `{"settings":{"GitHubClientID":"Ov23test","AzureClientID":"azure-app","AzureTenant":"contoso.onmicrosoft.com"}}`
	if err := os.WriteFile(filepath.Join(dir, configFile), []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatal(err)
	}
	settings, err := repo.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if settings.GitHubClientID != "Ov23test" || settings.AzureClientID != "azure-app" || settings.AzureTenant != "contoso.onmicrosoft.com" {
		t.Errorf("OAuth settings lost: %+v", settings)
	}
}
