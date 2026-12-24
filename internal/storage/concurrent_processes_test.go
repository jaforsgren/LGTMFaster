package storage

import (
	"os"
	"testing"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
)

// twoProcesses opens the same config twice, as the running TUI and lgtmfaster link do.
func twoProcesses(t *testing.T) (*LocalRepository, *LocalRepository) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	tui, err := NewLocalRepository()
	if err != nil {
		t.Fatal(err)
	}
	if err := tui.SaveSettings(domain.Settings{}.WithDefaults()); err != nil {
		t.Fatal(err)
	}
	cli, err := NewLocalRepository()
	if err != nil {
		t.Fatal(err)
	}
	return tui, cli
}

var cliLink = domain.RepositoryLink{ID: "cli", RepoFullName: "owner/repo", LocalPath: "/src/repo"}

func TestLocalRepository_SeesALinkAnotherProcessSaved(t *testing.T) {
	tui, cli := twoProcesses(t)

	if err := cli.SaveRepositoryLink(cliLink); err != nil {
		t.Fatal(err)
	}

	links, err := tui.ListRepositoryLinks()
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 || links[0].ID != cliLink.ID {
		t.Errorf("links = %+v, want the CLI's link", links)
	}
}

func TestLocalRepository_KeepsALinkAnotherProcessSavedWhenWriting(t *testing.T) {
	tui, cli := twoProcesses(t)
	if err := cli.SaveRepositoryLink(cliLink); err != nil {
		t.Fatal(err)
	}

	settings := domain.Settings{}.WithDefaults()
	settings.HideOldOtherPRs = true
	if err := tui.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}

	reopened, err := NewLocalRepository()
	if err != nil {
		t.Fatal(err)
	}
	links, _ := reopened.ListRepositoryLinks()
	saved, _ := reopened.GetSettings()
	if len(links) != 1 || !saved.HideOldOtherPRs {
		t.Errorf("links = %+v, settings = %+v; want both writes kept", links, saved)
	}
}

func TestLocalRepository_KeepsItsConfigWhenTheFileIsUnreadable(t *testing.T) {
	tui, _ := twoProcesses(t)
	if err := tui.SaveRepositoryLink(cliLink); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tui.configPath, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	links, err := tui.ListRepositoryLinks()
	if err != nil || len(links) != 1 {
		t.Errorf("links = %+v, err = %v; want the config in memory kept", links, err)
	}
}
