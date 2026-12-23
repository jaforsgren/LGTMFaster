package ui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/johanforsgren/lgtmfaster/internal/domain"
	"github.com/johanforsgren/lgtmfaster/internal/logger"
	"github.com/johanforsgren/lgtmfaster/internal/ui/components"
)

// RecentRunsLoadedMsg carries the user's runs within the news window, which the news picks from.
type RecentRunsLoadedMsg struct {
	runs           []domain.PipelineRun
	failedPATCount int
}

// openNews lists the news the dashboard's News pane shows, loading the pull requests first if
// needed, and keeps it fresh with the auto-refresh.
func (m Model) openNews() (Model, tea.Cmd) {
	if len(m.providers) == 0 && m.provider == nil {
		m.statusBar.SetMessage("No active PAT. Please select a PAT first.", true)
		return m, nil
	}
	m.state = ViewNews
	m.topBar.SetView(components.ViewNameNews)
	m.updateShortcuts()
	m.dashboardView.SetPRs(m.prListView.AllPRs())
	cmds := []tea.Cmd{m.loadRecentRuns(), m.startPipelineWatch()}
	if len(m.prListView.AllPRs()) == 0 && !m.loadingState.IsLoading {
		cmds = append(cmds, m.loadPRsWithCache())
	} else {
		cmds = append(cmds, m.loadDashboardActivity())
	}
	return m, tea.Batch(cmds...)
}

// loadRecentRuns fetches the runs of every PAT that supports pipelines within the news window;
// without any the news holds only pull requests.
func (m Model) loadRecentRuns() tea.Cmd {
	providers := m.pipelineProviders()
	ctx, since := m.ctx, m.dashboardView.NewsSince()
	return func() tea.Msg {
		runs, failedPATCount := collectFromPipelineProviders(providers, "LOAD_RECENT_PIPELINE_RUNS",
			func(patID string, provider domain.Provider) ([]domain.PipelineRun, error) {
				runs, err := provider.(domain.PipelineProvider).ListRecentPipelineRuns(ctx, since)
				for i := range runs {
					tagPipelineRun(&runs[i], patID, provider.GetType())
				}
				return runs, err
			})
		return RecentRunsLoadedMsg{runs: runs, failedPATCount: failedPATCount}
	}
}

func (m Model) handleRecentRunsLoaded(msg RecentRunsLoadedMsg) (Model, tea.Cmd) {
	m.dashboardView.SetRecentRuns(msg.runs)
	if msg.failedPATCount > 0 {
		m.statusBar.SetMessage(fmt.Sprintf("Failed to load recent pipeline runs for %d PAT(s)", msg.failedPATCount), true)
	}
	return m, nil
}

// refreshNewsActivity fetches the activity of every followed pull request again, keeping what is
// shown until it arrives, for a watch tick.
func (m Model) refreshNewsActivity() tea.Cmd {
	return m.loadActivityOf(m.dashboardView.StaleActivity())
}

// refreshNews reloads the pull requests, their activity and the runs.
func (m Model) refreshNews() (Model, tea.Cmd) {
	m.dashboardView.ResetDetails()
	m.loadingState = LoadingState{}
	m.prCache = nil
	return m, tea.Batch(m.loadPRsStreaming(), m.loadRecentRuns())
}

// watchNews reloads everything the news is made of, in the background, for an auto-refresh tick.
func (m Model) watchNews() tea.Cmd {
	cmds := []tea.Cmd{m.loadRecentRuns(), m.refreshNewsActivity()}
	if !m.loadingState.IsLoading {
		cmds = append(cmds, m.loadPRsInBackground())
	}
	return tea.Batch(cmds...)
}

// markRunViewed records that the user opened the run, which takes it out of the news until it
// changes, unless it is its pipeline's latest failed run.
func (m Model) markRunViewed(run domain.PipelineRun) {
	viewedAt := time.Now()
	m.dashboardView.MarkRunViewed(run.FavoriteKey(), viewedAt)
	if err := m.repository.MarkPipelineRunViewed(run.FavoriteKey(), viewedAt); err != nil {
		logger.LogError("MARK_PIPELINE_RUN_VIEWED", run.FavoriteKey(), err)
	}
}

func handleNewsKey(m Model) (Model, tea.Cmd) {
	return m.openNews()
}

func handleNewsCommand(m Model, args []string) (Model, tea.Cmd) {
	return m.openNews()
}
