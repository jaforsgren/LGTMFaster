package ui

import (
	"reflect"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/logger"
	"github.com/jaforsgren/LGTMFaster/internal/session"
)

const noSessionMessage = "No previous session to resume"

// sessionSaveInterval is the least time between two saves of a changing session.
const sessionSaveInterval = 500 * time.Millisecond

var sessionViews = map[ViewState]domain.SessionView{
	ViewAccounts:     domain.SessionViewAccounts,
	ViewPRList:       domain.SessionViewPRList,
	ViewPRInspect:    domain.SessionViewPRInspect,
	ViewPipelineList: domain.SessionViewPipelines,
	ViewPipelineRuns: domain.SessionViewPipelineRuns,
	ViewPipelineRun:  domain.SessionViewPipelineRun,
	ViewDashboard:    domain.SessionViewDashboard,
	ViewNews:         domain.SessionViewNews,
	// The logs resume as their run, since they are reread on opening anyway.
	ViewPipelineLog: domain.SessionViewPipelineRun,
}

// captureSession records the view, its selection and which details panes are open.
func (m Model) captureSession() domain.Session {
	captured := domain.Session{
		Common:               session.Common{TopBarHidden: m.topBarHidden},
		PRListPaneOpen:       m.prListView.IsPreviewOpen(),
		PipelineListPaneOpen: m.pipelineListView.IsPreviewOpen(),
		PipelineRunsPaneOpen: m.pipelineRunsView.IsPreviewOpen(),
	}
	captured.SetView(sessionViews[m.state])

	if pr := m.prInspect.GetPR(); m.state == ViewPRInspect && pr != nil {
		captured.SetPRKey(pr.Key())
	} else if pr := m.prListView.GetSelectedPR(); pr != nil {
		captured.SetPRKey(pr.Key())
	}

	if pipeline := m.pipelineRunsView.GetPipeline(); pipeline != nil && (m.state == ViewPipelineRuns || m.state == ViewPipelineRun || m.state == ViewPipelineLog) {
		captured.SetPipelineKey(pipeline.FavoriteKey())
	} else if node := m.pipelineListView.GetSelectedNode(); node != nil {
		captured.SetPipelineKey(node.Key)
	}

	if run := m.pipelineRunView.GetRun(); run != nil && (m.state == ViewPipelineRun || m.state == ViewPipelineLog) {
		captured.SetRunKey(run.FavoriteKey())
	} else if run := m.pipelineRunsView.GetSelectedRun(); run != nil {
		captured.SetRunKey(run.FavoriteKey())
	}
	return captured
}

func (m *Model) saveSession() {
	captured := m.captureSession()
	if err := m.repository.SaveSession(captured); err != nil {
		logger.LogError("SAVE_SESSION", "session", err)
		return
	}
	m.savedSession = captured
	m.sessionSavedAt = time.Now()
}

// saveSessionIfChanged saves a changed view or selection, at most once per sessionSaveInterval so
// holding j does not write the file on every row. Quitting always saves the final state.
func (m *Model) saveSessionIfChanged(now time.Time) {
	if now.Sub(m.sessionSavedAt) < sessionSaveInterval {
		return
	}
	if reflect.DeepEqual(m.captureSession(), m.savedSession) {
		return
	}
	m.saveSession()
}

// quit saves where the user is, like postOffice, so the next start resumes there.
func (m Model) quit() (Model, tea.Cmd) {
	m.saveSession()
	return m, tea.Quit
}

// loadSession reopens the saved details panes straight away and keeps the rest of the session to
// resume once the PRs or pipelines it points at have loaded.
func (m Model) loadSession() Model {
	session, err := m.repository.GetSession()
	if err != nil {
		logger.LogError("LOAD_SESSION", "session", err)
		return m
	}

	panes := []struct {
		open bool
		list splitList
	}{
		{session.PRListPaneOpen, m.prListView},
		{session.PipelineListPaneOpen, m.pipelineListView},
		{session.PipelineRunsPaneOpen, m.pipelineRunsView},
	}
	for _, pane := range panes {
		if pane.open != pane.list.IsPreviewOpen() {
			pane.list.TogglePreview()
		}
	}

	if session.View != "" && session.CurrentView() != domain.SessionViewAccounts {
		m.lastSession = &session
	}
	m.topBarHidden = session.TopBarHidden
	m.savedSession = session
	return m
}

// handleSessionCommand resumes the session saved when the app last quit, like postOffice's
// :session; the app itself always starts on the dashboard.
func handleSessionCommand(m Model, args []string) (Model, tea.Cmd) {
	if m.lastSession == nil {
		m.statusBar.SetMessage(noSessionMessage, true)
		return m, nil
	}
	session := *m.lastSession
	m.resume = &session

	if resumed, cmd, ok := m.startResumedView(); ok {
		if !resumed.pipelineListView.HasPipelines() {
			return resumed, cmd
		}
		resumed, resumeCmd := resumed.resumePipelines()
		return resumed, tea.Batch(cmd, resumeCmd)
	}
	if len(m.prListView.AllPRs()) == 0 {
		return m, m.loadPRsWithCache()
	}
	return m.resumePRs(true)
}

// startResumedView opens the view family of the session being resumed, once the accounts have connected.
func (m Model) startResumedView() (Model, tea.Cmd, bool) {
	if m.resume == nil || !m.resume.IsPipelineView() {
		return m, nil, false
	}
	model, cmd := m.openPipelineList()
	return model, cmd, true
}

// resumePRs selects the session's PR as soon as it is listed, and reopens it if it was inspected.
// Once every account has loaded without finding it, the resume is given up.
func (m Model) resumePRs(loadingDone bool) (Model, tea.Cmd) {
	if m.resume == nil || m.resume.IsPipelineView() {
		return m, nil
	}
	if m.resume.CurrentView() == domain.SessionViewDashboard {
		m.resume = nil
		return m.openDashboard()
	}
	if m.resume.CurrentView() == domain.SessionViewNews {
		m.resume = nil
		return m.openNews()
	}
	if !m.prListView.SelectPR(m.resume.PRKey()) {
		if loadingDone {
			m.resume = nil
		}
		return m, nil
	}

	inspect := m.resume.CurrentView() == domain.SessionViewPRInspect
	m.resume = nil
	m = m.showPRList()
	if inspect {
		return handleEnterKey(m)
	}
	return m, nil
}

// resumePipelines selects the session's pipeline and, for the runs and run views, opens it.
func (m Model) resumePipelines() (Model, tea.Cmd) {
	if m.resume == nil || !m.resume.IsPipelineView() {
		return m, m.loadPipelinePreview()
	}
	if !m.pipelineListView.SelectNode(m.resume.PipelineKey()) {
		m.resume = nil
		return m, nil
	}

	pipeline := m.pipelineListView.GetSelectedPipeline()
	if m.resume.CurrentView() == domain.SessionViewPipelines || pipeline == nil {
		m.resume = nil
		return m, m.loadPipelinePreview()
	}
	return m.enterPipelineRuns(*pipeline)
}

// resumePipelineRuns selects the session's run once the runs are listed, and reopens it if it was
// open.
func (m Model) resumePipelineRuns() (Model, tea.Cmd) {
	if m.resume == nil || m.state != ViewPipelineRuns {
		return m, m.loadPipelinePreview()
	}

	found := m.pipelineRunsView.SelectRun(m.resume.RunKey())
	openRun := m.resume.CurrentView() == domain.SessionViewPipelineRun
	m.resume = nil
	if run := m.pipelineRunsView.GetSelectedRun(); found && openRun && run != nil {
		return m.enterPipelineRun(*run)
	}
	return m, m.loadPipelinePreview()
}
