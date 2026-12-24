package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
)

// newsTestModel has a failed run and a succeeded one of the user's, both finished a little while ago.
func newsTestModel(t *testing.T) (Model, *mockPipelineProvider) {
	t.Helper()
	m, provider := activeRunsTestModel(t)
	failed := testRun(domain.PipelineStatusFailed)
	failed.PipelineName = "nightly"
	failed.SourceBranch = "main"
	failed.QueuedAt = time.Now().Add(-10 * time.Minute)
	failed.FinishedAt = time.Now().Add(-5 * time.Minute)
	succeeded := failed
	succeeded.ID, succeeded.PipelineID, succeeded.PipelineName, succeeded.Status = 101, 8, "deploy", domain.PipelineStatusSucceeded
	provider.recentRuns = []domain.PipelineRun{failed, succeeded}
	provider.run = &succeeded
	return m, provider
}

func openedNews(t *testing.T) (Model, *mockPipelineProvider) {
	t.Helper()
	m, provider := newsTestModel(t)
	m, cmd := m.commandRegistry.ExecuteCommand(m, "n", nil)
	if m.state != ViewNews {
		t.Fatalf("expected :n to open the news, got %v", m.state)
	}
	m, _ = m.handleRecentRunsLoaded(findMsg[RecentRunsLoadedMsg](t, cmd))
	return m, provider
}

func TestNewsCommand_ListsTheUsersRecentRunsWithinTheNewsWindow(t *testing.T) {
	m, provider := openedNews(t)

	view := m.View()
	for _, text := range []string{"News", "nightly  (failed on main)", "deploy  (succeeded on main)"} {
		if !strings.Contains(view, text) {
			t.Errorf("expected %q in the News view", text)
		}
	}
	if since := time.Since(provider.recentSince); since < domain.DefaultNewsWindowHours*time.Hour-time.Minute {
		t.Errorf("expected the runs fetched from the news window back, got %v back", since)
	}
}

func TestNews_OpeningARunTakesItOutOfTheNewsUnlessItFailed(t *testing.T) {
	m, _ := openedNews(t)
	m, _ = handleDownKey(m)
	if run := m.newsView.GetSelectedRun(); run == nil || run.PipelineName != "deploy" {
		t.Fatalf("expected the deploy run selected, got %v", run)
	}

	m, _ = handleEnterKey(m)
	if m.state != ViewPipelineRun {
		t.Fatalf("expected enter to open the run, got %v", m.state)
	}
	if _, stored := m.repository.(*mockRepository).runLastViewed[testRunKey(101)]; !stored {
		t.Error("expected the run's view time to be stored")
	}
	m, _ = handleQuitKey(m)

	if m.state != ViewNews {
		t.Fatalf("expected back to return to the news, got %v", m.state)
	}
	view := m.View()
	if strings.Contains(view, "deploy  (succeeded") || !strings.Contains(view, "nightly  (failed") {
		t.Error("expected the opened run gone and the failed one kept")
	}
}

func testRunKey(id int) string {
	run := testRun(domain.PipelineStatusSucceeded)
	run.ID = id
	return run.FavoriteKey()
}

func TestNews_RunsAlsoShowInTheDashboardsNewsPane(t *testing.T) {
	m, _ := newsTestModel(t)

	m, cmd := m.openDashboard()
	m, _ = m.handleRecentRunsLoaded(findMsg[RecentRunsLoadedMsg](t, cmd))

	if !strings.Contains(m.View(), "nightly  (failed on main)") {
		t.Error("expected the failed run in the dashboard's News pane")
	}
}

func TestNews_WatchTickReloadsRunsActivityAndPullRequests(t *testing.T) {
	m, _ := openedNews(t)

	_, cmd := m.handleAutoRefreshTick(kit.AutoRefreshTickMsg{Generation: m.autoRefreshGeneration})

	msgs := runCmd(cmd)
	var runs, prs bool
	for _, msg := range msgs {
		switch loaded := msg.(type) {
		case RecentRunsLoadedMsg:
			runs = true
		case PRsLoadedMsg:
			prs = loaded.background
		}
	}
	if !runs || !prs {
		t.Errorf("expected the tick to reload the runs and, in the background, the PRs; got %T", msgs)
	}
}

func TestNews_BackGoesToTheDashboard(t *testing.T) {
	m, _ := openedNews(t)

	m, _ = handleQuitKey(m)

	if m.state != ViewDashboard {
		t.Errorf("expected back from the news to open the dashboard, got %v", m.state)
	}
}

func TestNews_FilterNarrowsTheList(t *testing.T) {
	m, _ := openedNews(t)
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(keyFilter)})
	m = updated.(Model)

	for _, r := range "night" {
		updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}

	view := m.View()
	if !strings.Contains(view, "nightly") || strings.Contains(view, "deploy  (") {
		t.Error("expected only the nightly run to match the filter")
	}
}

func TestNews_ListedInTheModes(t *testing.T) {
	for _, mode := range NewCommandRegistry().Modes() {
		if mode.Name == "News" && mode.Keys == keyNews && strings.Contains(mode.Commands, ":news :n") {
			return
		}
	}
	t.Error("expected the News mode with its key and commands")
}
