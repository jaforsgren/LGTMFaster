package views

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

// newsView shares newsDashboard's feed with a failed nightly run on top of its pull request news.
func newsView(t *testing.T) (*NewsViewModel, *DashboardViewModel) {
	t.Helper()
	dashboard := newsDashboard(t)
	dashboard.SetRecentRuns([]domain.PipelineRun{newsRun(2, "nightly", domain.PipelineStatusFailed, time.Minute)})
	m := NewNewsView(dashboard.NewsFeed())
	m.SetSize(160, 30)
	return m, dashboard
}

func TestNewsView_ListsTheFeedItSharesWithTheDashboard(t *testing.T) {
	m, _ := newsView(t)

	view := m.View()

	for _, text := range []string{"News", "(3)", "nightly  (failed on main)", "Anna approved", "Bob commented: Thanks, +1 more", "Proj/api"} {
		if !strings.Contains(view, text) {
			t.Errorf("expected %q in the News view", text)
		}
	}
	if m.GetSelectedRun() == nil || m.GetSelectedRun().PipelineName != "nightly" {
		t.Errorf("expected the newest news, the failed run, selected, got %v", m.GetSelectedRun())
	}
}

func TestNewsView_FollowsChangesToTheFeedAndKeepsItsCursor(t *testing.T) {
	m, dashboard := newsView(t)
	m.MoveDown()
	if m.GetSelectedPR() == nil || m.GetSelectedPR().Title != "Needs my eyes" {
		t.Fatalf("expected Needs my eyes selected, got %v", m.GetSelectedPR())
	}

	dashboard.SetRecentRuns(nil)

	if m.GetSelectedPR() == nil || m.GetSelectedPR().Title != "Needs my eyes" {
		t.Errorf("expected the cursor to stay on Needs my eyes, got %v", m.GetSelectedPR())
	}
	if strings.Contains(m.View(), "nightly") {
		t.Error("expected the run gone from the News view")
	}
}

func TestNewsView_FilterMatchesPipelinesAndPullRequests(t *testing.T) {
	m, _ := newsView(t)
	m.ActivateFilter()

	for _, r := range "night" {
		m.UpdateFilter(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}

	view := m.View()
	if !strings.Contains(view, "nightly") || strings.Contains(view, "Needs my eyes") {
		t.Error("expected only the nightly run to match")
	}
	m.ClearFilter()
	if !strings.Contains(m.View(), "Needs my eyes") {
		t.Error("expected every item back once the filter is cleared")
	}
}

func TestNewsView_DetailsPaneShowsEverythingThatHappened(t *testing.T) {
	m, _ := newsView(t)
	m.MoveDown()
	m.MoveDown()
	m.TogglePreview()

	view := m.View()

	for _, text := range []string{newsActivityTitle, "Bob commented: Thanks", "Bob commented: Why?"} {
		if !strings.Contains(view, text) {
			t.Errorf("expected %q in the details pane", text)
		}
	}
	if strings.Contains(view, "Johan pushed") {
		t.Error("expected the user's own push left out")
	}
}

func TestNewsView_RunDetailsPaneShowsTheRun(t *testing.T) {
	m, _ := newsView(t)
	m.TogglePreview()

	view := m.View()

	for _, text := range []string{"Run 20261212.1", "Pipeline:", "nightly", "failed"} {
		if !strings.Contains(view, text) {
			t.Errorf("expected %q in the details pane", text)
		}
	}
}

func TestNewsView_SaysWhenItIsLoadingOrEmpty(t *testing.T) {
	feed := NewNewsFeed()
	m := NewNewsView(feed)
	m.SetSize(160, 30)

	if !strings.Contains(m.View(), newsLoadingText) {
		t.Error("expected the News view to say it is loading")
	}
	feed.SetRuns(nil)
	if !strings.Contains(m.View(), newsEmptyText) {
		t.Error("expected the News view to say there is nothing new")
	}
}
