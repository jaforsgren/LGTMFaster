package ui

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/storage"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
)

// TestMain keeps every test from handing URLs, files or folders to the system: nothing a test
// "opens" may launch a browser or file manager on the developer's machine.
func TestMain(m *testing.M) {
	kit.OpenURL = func(string) error { return nil }
	kit.RevealPath = func(string) error { return nil }
	writeClipboard = func(string) error { return nil }
	os.Exit(m.Run())
}

// recordOpened makes kit.OpenURL collect what it is asked to open, for the duration of the test.
func recordOpened(t *testing.T) *[]string {
	t.Helper()
	var opened []string
	previous := kit.OpenURL
	kit.OpenURL = func(target string) error {
		opened = append(opened, target)
		return nil
	}
	t.Cleanup(func() { kit.OpenURL = previous })
	return &opened
}

// recordClipboard makes writeClipboard collect what is copied, for the duration of the test.
func recordClipboard(t *testing.T) *[]string {
	t.Helper()
	var copied []string
	previous := writeClipboard
	writeClipboard = func(text string) error {
		copied = append(copied, text)
		return nil
	}
	t.Cleanup(func() { writeClipboard = previous })
	return &copied
}

// testModelConfig is what newTestModel builds the model from; options change it.
type testModelConfig struct {
	width      int
	height     int
	state      *ViewState
	repository *mockRepository
}

type testModelOption func(*testModelConfig)

func withSize(width, height int) testModelOption {
	return func(c *testModelConfig) { c.width, c.height = width, height }
}

func withState(state ViewState) testModelOption {
	return func(c *testModelConfig) { c.state = &state }
}

func withRepository(repository *mockRepository) testModelOption {
	return func(c *testModelConfig) { c.repository = repository }
}

// newTestModel is a model sized to the layout test terminal on an empty mock repository, with HOME
// and the config directory in a temp directory so nothing touches the developer's config.
func newTestModel(t *testing.T, opts ...testModelOption) Model {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv(storage.ConfigDirEnv, filepath.Join(home, "config"))
	config := testModelConfig{
		width:      layoutTestWidth,
		height:     layoutTestHeight,
		repository: &mockRepository{pats: map[string]*domain.PAT{}},
	}
	for _, opt := range opts {
		opt(&config)
	}
	updated, _ := NewModel(config.repository).Update(tea.WindowSizeMsg{Width: config.width, Height: config.height})
	m := updated.(Model)
	if config.state != nil {
		m.state = *config.state
	}
	return m
}
