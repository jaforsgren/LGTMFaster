package ui

import (
	"strings"
	"testing"

	"github.com/jaforsgren/LGTMFaster/internal/ui/views"
)

func TestModes_ListsEveryModeWithARegisteredCommand(t *testing.T) {
	registry := NewCommandRegistry()

	modes := registry.Modes()

	if len(modes) != len(dashboardModes) {
		t.Fatalf("got %d modes, want %d: a mode names a command that is not registered", len(modes), len(dashboardModes))
	}
	want := map[string]views.DashboardMode{
		"Dashboard":    {Name: "Dashboard", Keys: keyDashboard, Commands: ":dashboard :dash :d"},
		"New PR":       {Name: "New PR", Keys: "pr", Commands: ":pr <repo>:<branch>"},
		"Linked repos": {Name: "Linked repos", Commands: ":repos"},
	}
	for _, mode := range modes {
		if expected, ok := want[mode.Name]; ok && mode != expected {
			t.Errorf("mode = %+v, want %+v", mode, expected)
		}
	}
}

func TestDashboard_ShowsTheModesPaneWhenWideEnough(t *testing.T) {
	m := newDashboardModesTestModel(t, 220)
	if !strings.Contains(m.dashboardView.View(), ":pipelines :pl :pipes") {
		t.Error("expected the Modes pane on a wide dashboard")
	}

	m = newDashboardModesTestModel(t, layoutTestWidth)
	if strings.Contains(m.dashboardView.View(), ":pipelines :pl :pipes") {
		t.Error("expected no Modes pane on a narrow dashboard")
	}
}

func newDashboardModesTestModel(t *testing.T, width int) Model {
	t.Helper()
	m, _ := sortTestModel(t)
	m.dashboardView.SetModes(m.commandRegistry.Modes())
	m.dashboardView.SetSize(width, 40)
	return m
}

func TestDashboard_FillsTheTerminalWithTheModesPane(t *testing.T) {
	const wideTerminal = 220
	for _, height := range []int{layoutTestHeight, 30} {
		m := newTestModel(t, withSize(wideTerminal, height))
		m.prListView.SetPRs(layoutTestPRs())
		m.dashboardView.SetPRs(layoutTestPRs())
		m.state = ViewDashboard
		if !strings.Contains(m.View(), dashboardModesTitleForTest) {
			t.Fatalf("height %d: expected the Modes pane", height)
		}
		assertFillsTerminal(t, "dashboard with modes", m, wideTerminal, height)
	}
}

const dashboardModesTitleForTest = "Modes"
