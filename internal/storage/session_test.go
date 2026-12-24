package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/session"
)

func writeConfig(t *testing.T, dir, content string) string {
	t.Helper()
	path := filepath.Join(dir, configFile)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestNewLocalRepository_MovesTheSessionAndTopBarToSessionJSON(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(ConfigDirEnv, dir)
	path := writeConfig(t, dir, `{"pats":[],"settings":{"TopBarHidden":true},"session":{"View":"pr_inspect","PRKey":"pat/owner/repo#42","RunKey":"run-1","PRListPaneOpen":true}}`)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatal(err)
	}

	got, err := repo.GetSession()
	if err != nil {
		t.Fatal(err)
	}
	if got.CurrentView() != domain.SessionViewPRInspect || got.PRKey() != "pat/owner/repo#42" || got.RunKey() != "run-1" {
		t.Errorf("session lost in the move: %+v", got)
	}
	if !got.TopBarHidden || !got.PRListPaneOpen {
		t.Errorf("top bar or panes lost in the move: %+v", got)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, moved := range []string{`"session"`, "top_bar_hidden", "TopBarHidden"} {
		if strings.Contains(string(data), moved) {
			t.Errorf("config.json still keeps %s:\n%s", moved, data)
		}
	}
	if info, err := os.Stat(filepath.Join(dir, session.FileName)); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("expected an owner-only session.json, got %v (%v)", info, err)
	}
}

func TestNewLocalRepository_KeepsAnExistingSessionJSONWhenMigrating(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(ConfigDirEnv, dir)
	existing := domain.Session{}
	existing.SetView(domain.SessionViewPipelines)
	if err := session.Save(filepath.Join(dir, session.FileName), existing); err != nil {
		t.Fatal(err)
	}
	writeConfig(t, dir, `{"pats":[],"settings":{"top_bar_hidden":true},"session":{"View":"pr_list"}}`)

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatal(err)
	}

	got, _ := repo.GetSession()
	if got.CurrentView() != domain.SessionViewPipelines || !got.TopBarHidden {
		t.Errorf("expected the existing view kept and the top bar moved, got %+v", got)
	}
}

func TestNewLocalRepository_LeavesACurrentConfigAlone(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(ConfigDirEnv, dir)
	writeConfig(t, dir, `{"pats":[],"settings":{}}`)

	if _, err := NewLocalRepository(); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(dir, session.FileName)); !os.IsNotExist(err) {
		t.Errorf("expected no session.json without a session to move, got %v", err)
	}
}
