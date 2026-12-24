package ui

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/signin/signintest"
)

func sessionTestPR() domain.PullRequest {
	return domain.PullRequest{Number: 42, AccountID: testAccountID, Repository: domain.Repo{FullName: "owner/repo"}}
}

// sessionAt is a session saved in view with the given selections; "" leaves one unselected.
func sessionAt(view domain.SessionView, prKey, pipelineKey, runKey string) domain.Session {
	var saved domain.Session
	saved.SetView(view)
	if prKey != "" {
		saved.SetPRKey(prKey)
	}
	if pipelineKey != "" {
		saved.SetPipelineKey(pipelineKey)
	}
	if runKey != "" {
		saved.SetRunKey(runKey)
	}
	return saved
}

func withPanes(saved domain.Session, prList, pipelineList, pipelineRuns bool) domain.Session {
	saved.PRListPaneOpen, saved.PipelineListPaneOpen, saved.PipelineRunsPaneOpen = prList, pipelineList, pipelineRuns
	return saved
}

func ptr[T any](value T) *T { return &value }

func quitsWith(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestCtrlC_QuitsFromEveryViewAndSavesTheSession(t *testing.T) {
	for _, state := range allViewStates {
		repository := &mockRepository{accounts: map[string]*domain.Account{}}
		m := newTestModel(t)
		m.repository = repository
		m.state = state

		updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})

		if !quitsWith(cmd) {
			t.Errorf("view %v: expected ctrl+c to quit", state)
		}
		if repository.session.CurrentView() != sessionViews[updated.(Model).state] {
			t.Errorf("view %v: expected the session to be saved as %q, got %q", state, sessionViews[state], repository.session.CurrentView())
		}
	}
}

func TestCaptureSession_RecordsInspectedPRAndOpenPanes(t *testing.T) {
	m := newTestModel(t)
	pr := sessionTestPR()
	m.prListView.SetPRs([]domain.PullRequest{pr})
	m.prListView.TogglePreview()
	m.state = ViewPRInspect
	m.prInspect.SetPR(&pr)

	session := m.captureSession()

	if session.CurrentView() != domain.SessionViewPRInspect || session.PRKey() != pr.Key() {
		t.Errorf("expected the inspected PR in the session, got %+v", session)
	}
	if !session.PRListPaneOpen || session.PipelineListPaneOpen {
		t.Errorf("expected only the PR list pane to be recorded open, got %+v", session)
	}
}

func TestLoadSession_ReopensPanesAndKeepsTheSessionForResume(t *testing.T) {
	repository := &mockRepository{
		accounts: map[string]*domain.Account{},
		session:  withPanes(sessionAt(domain.SessionViewPRList, "key", "", ""), false, false, true),
	}

	m := NewModel(repository, signintest.NewAuthenticator())

	if !m.pipelineRunsView.IsPreviewOpen() || m.prListView.IsPreviewOpen() {
		t.Error("expected only the saved runs pane to be reopened")
	}
	if m.resume != nil {
		t.Error("expected the app not to resume on its own")
	}
	if m.lastSession == nil || m.lastSession.PRKey() != "key" {
		t.Errorf("expected the session kept for :session, got %+v", m.lastSession)
	}
}

func TestStartup_OpensTheDashboard(t *testing.T) {
	repository := &mockRepository{accounts: map[string]*domain.Account{}, session: sessionAt(domain.SessionViewPipelines, "", "", "")}
	m := NewModel(repository, signintest.NewAuthenticator())

	updated, _ := m.Update(AccountsLoadedMsg{accounts: []domain.Account{{ID: testAccountID, Name: "ado", Auth: domain.AuthMethodPAT, Provider: domain.ProviderGitHub, IsSelected: true, IsPrimary: true}}})
	m = updated.(Model)
	updated, cmd := m.Update(AccountConnectedMsg{account: m.accounts[0], provider: &mockProvider{}})
	m = updated.(Model)

	if m.state != ViewDashboard || cmd == nil {
		t.Errorf("expected startup on the dashboard while PRs load, got %v", m.state)
	}
}

func TestSessionCommand_ResumesTheInspectedPR(t *testing.T) {
	m := newPRTestModel(t, &mockProvider{})
	pr := sessionTestPR()
	m.prListView.SetPRs([]domain.PullRequest{pr})
	m.lastSession = ptr(sessionAt(domain.SessionViewPRInspect, pr.Key(), "", ""))
	m.state = ViewDashboard

	m, _ = handleSessionCommand(m, nil)

	if m.state != ViewPRInspect || m.prListView.GetSelectedPR().Key() != pr.Key() {
		t.Errorf("expected :session to reopen the inspected PR, got %v", m.state)
	}
}

func TestSessionCommand_ResumesAPipelineWhosePipelinesAreLoaded(t *testing.T) {
	pipeline := testPipeline()
	m := createPipelineTestModel(t, &mockPipelineProvider{pipelines: []domain.Pipeline{pipeline}})
	m.pipelineListView.SetPipelines([]domain.Pipeline{pipeline})
	m.lastSession = ptr(sessionAt(domain.SessionViewPipelineRuns, "", pipeline.FavoriteKey(), ""))

	m, _ = handleSessionCommand(m, nil)

	if m.state != ViewPipelineRuns {
		t.Errorf("expected :session to reopen the pipeline's runs, got %v", m.state)
	}
}

func TestSessionCommand_WithoutASession(t *testing.T) {
	m := newTestModel(t, withState(ViewPRInspect))

	m, _ = handleSessionCommand(m, nil)

	if m.statusBar.Message() != noSessionMessage {
		t.Errorf("expected %q, got %q", noSessionMessage, m.statusBar.Message())
	}
}

func TestLoadSession_AccountsViewHasNothingToResume(t *testing.T) {
	m := NewModel(&mockRepository{accounts: map[string]*domain.Account{}, session: sessionAt(domain.SessionViewAccounts, "", "", "")}, signintest.NewAuthenticator())

	if m.resume != nil {
		t.Errorf("expected nothing to resume, got %+v", m.resume)
	}
}

func TestResumePRs_ReopensTheInspectedPR(t *testing.T) {
	m := newTestModel(t, withState(ViewPRInspect))
	m.state = ViewPRList
	pr := sessionTestPR()
	m.resume = ptr(sessionAt(domain.SessionViewPRInspect, pr.Key(), "", ""))

	m, _ = m.resumePRs(false)
	if m.resume == nil {
		t.Fatal("expected to keep waiting while the PR is not listed yet")
	}

	other := pr
	other.Number = 1
	m.prListView.SetPRs([]domain.PullRequest{other, pr})
	m, _ = m.resumePRs(false)

	if m.resume != nil {
		t.Error("expected the resume to be done")
	}
	if m.state != ViewPRInspect || m.prListView.GetSelectedPR().Number != pr.Number {
		t.Errorf("expected #%d to be inspected, got state %v", pr.Number, m.state)
	}
}

func TestResumePRs_GivesUpWhenLoadingEndsWithoutThePR(t *testing.T) {
	m := newTestModel(t, withState(ViewPRInspect))
	m.state = ViewPRList
	m.resume = ptr(sessionAt(domain.SessionViewPRInspect, "missing", "", ""))

	m, _ = m.resumePRs(true)

	if m.resume != nil || m.state != ViewPRList {
		t.Errorf("expected to give up and stay in the list, got resume %+v in %v", m.resume, m.state)
	}
}

func TestResumePipelines_ReopensTheRunThroughItsPipeline(t *testing.T) {
	pipeline := testPipeline()
	run := testRun(domain.PipelineStatusSucceeded)
	provider := &mockPipelineProvider{pipelines: []domain.Pipeline{pipeline}, runs: []domain.PipelineRun{run}, run: &run}
	m := createPipelineTestModel(t, provider)
	m.resume = ptr(sessionAt(domain.SessionViewPipelineRun, "", pipeline.FavoriteKey(), run.FavoriteKey()))

	m, _, ok := m.startResumedView()
	if !ok {
		t.Fatal("expected the pipeline session to open pipeline mode")
	}
	m, _ = m.handlePipelinesLoaded(PipelinesLoadedMsg{pipelines: []domain.Pipeline{pipeline}})
	if m.state != ViewPipelineRuns {
		t.Fatalf("expected the runs of the saved pipeline, got %v", m.state)
	}

	m, _ = m.handlePipelineRunsLoaded(PipelineRunsLoadedMsg{pipeline: pipeline.Identifier(), accountID: pipeline.AccountID, runs: []domain.PipelineRun{run}})

	if m.state != ViewPipelineRun || m.pipelineRunView.GetRun().ID != run.ID {
		t.Errorf("expected the saved run to be reopened, got %v", m.state)
	}
	if m.resume != nil {
		t.Error("expected the resume to be done")
	}
}

func TestSaveSessionIfChanged_ThrottlesSavingASelectionChange(t *testing.T) {
	repository := &mockRepository{accounts: map[string]*domain.Account{}}
	m := newTestModel(t, withState(ViewPRList))
	m.repository = repository
	first, second := sessionTestPR(), sessionTestPR()
	second.Number = 43
	m.prListView.SetPRs([]domain.PullRequest{first, second})

	m.saveSessionIfChanged(time.Now())
	if repository.session.PRKey() != first.Key() {
		t.Fatalf("expected the changed selection saved, got %+v", repository.session)
	}

	m.prListView.SelectPR(second.Key())
	m.saveSessionIfChanged(m.sessionSavedAt)
	if repository.session.PRKey() != first.Key() {
		t.Errorf("expected no save within the interval, got %+v", repository.session)
	}
	m.saveSessionIfChanged(m.sessionSavedAt.Add(sessionSaveInterval))
	if repository.session.PRKey() != second.Key() {
		t.Errorf("expected the latest selection saved after the interval, got %+v", repository.session)
	}
}

func TestToggleTopBar_SavesItInTheSession(t *testing.T) {
	repository := &mockRepository{accounts: map[string]*domain.Account{}}
	m := newTestModel(t)
	m.repository = repository

	m, _ = handleToggleTopBarKey(m)

	if !repository.session.TopBarHidden {
		t.Error("expected the hidden top bar saved in the session")
	}
}
