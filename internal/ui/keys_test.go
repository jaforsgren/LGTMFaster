package ui

import (
	"strings"
	"testing"
)

func TestHalfPageKeys_MoveHalfTheContentArea(t *testing.T) {
	m := newTestModel(t, withState(ViewPRList))
	m.prListView.SetPRs(layoutTestPRs())

	m, _ = pressKey(t, m, keyHalfPageDown)
	selected := m.prListView.GetSelectedPR()
	if selected == nil || selected.Number <= 1 {
		t.Fatalf("expected ctrl+d to move down, got %+v", selected)
	}
	m, _ = pressKey(t, m, keyHalfPageUp)
	if got := m.prListView.GetSelectedPR(); got == nil || got.Number >= selected.Number {
		t.Errorf("expected ctrl+u to move back up, got %+v", got)
	}
}

func TestHelpKey_ShowsTheCommands(t *testing.T) {
	m := newTestModel(t, withState(ViewPRList))
	m, _ = pressKey(t, m, keyHelp)
	if !strings.HasPrefix(m.statusBar.Message(), "Commands:") {
		t.Errorf("expected the help, got %q", m.statusBar.Message())
	}
}

func TestConfigCommand_IsTheSettingsEditor(t *testing.T) {
	registry := NewCommandRegistry()
	for _, name := range []string{"config", "settings", "s"} {
		if command, ok := registry.Resolve(name); !ok || command.Name != "config" {
			t.Errorf(":%s does not open the config", name)
		}
	}
}
