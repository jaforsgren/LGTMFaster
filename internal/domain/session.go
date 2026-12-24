package domain

import (
	"fmt"

	"github.com/jaforsgren/LGTMFaster/internal/session"
)

// SessionView names a view in the stored session, independent of the UI's view enumeration.
type SessionView string

const (
	SessionViewAccounts     SessionView = "accounts"
	SessionViewPRList       SessionView = "pr_list"
	SessionViewPRInspect    SessionView = "pr_inspect"
	SessionViewPipelines    SessionView = "pipelines"
	SessionViewPipelineRuns SessionView = "pipeline_runs"
	SessionViewPipelineRun  SessionView = "pipeline_run"
	SessionViewDashboard    SessionView = "dashboard"
	SessionViewNews         SessionView = "news"
)

// Session is where the UI was when it last quit, so the next start can resume there. Its
// selections are keyed by the list view they belong to.
type Session struct {
	session.Common
	PRListPaneOpen       bool `json:"pr_list_pane_open"`
	PipelineListPaneOpen bool `json:"pipeline_list_pane_open"`
	PipelineRunsPaneOpen bool `json:"pipeline_runs_pane_open"`
}

// CurrentView is the view the session was saved in.
func (s Session) CurrentView() SessionView {
	return SessionView(s.View)
}

// SetView records the view the session is saved in.
func (s *Session) SetView(view SessionView) {
	s.View = string(view)
}

// PRKey is the selected or inspected pull request, as PullRequest.Key returns it.
func (s Session) PRKey() string {
	return s.Selection(string(SessionViewPRList))
}

// SetPRKey records the selected or inspected pull request.
func (s *Session) SetPRKey(key string) {
	s.Select(string(SessionViewPRList), key)
}

// PipelineKey is the selected or opened pipeline, as Pipeline.FavoriteKey returns it.
func (s Session) PipelineKey() string {
	return s.Selection(string(SessionViewPipelines))
}

// SetPipelineKey records the selected or opened pipeline.
func (s *Session) SetPipelineKey(key string) {
	s.Select(string(SessionViewPipelines), key)
}

// RunKey is the selected or opened run, as PipelineRun.FavoriteKey returns it.
func (s Session) RunKey() string {
	return s.Selection(string(SessionViewPipelineRuns))
}

// SetRunKey records the selected or opened run.
func (s *Session) SetRunKey(key string) {
	s.Select(string(SessionViewPipelineRuns), key)
}

// IsPipelineView reports whether the session resumes in pipeline mode.
func (s Session) IsPipelineView() bool {
	view := s.CurrentView()
	return view == SessionViewPipelines || view == SessionViewPipelineRuns || view == SessionViewPipelineRun
}

// Key identifies a pull request across accounts, which can see the same repository.
func (pr PullRequest) Key() string {
	return fmt.Sprintf("%s/%s#%d", pr.AccountID, pr.Repository.FullName, pr.Number)
}
