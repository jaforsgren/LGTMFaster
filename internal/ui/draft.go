package ui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/johanforsgren/lgtmfaster/internal/domain"
	"github.com/johanforsgren/lgtmfaster/internal/logger"
)

const (
	draftStatusDelay      = 4 * time.Second
	draftErrorStatusDelay = 8 * time.Second
)

// PRDraftToggledMsg reports that a pull request was converted to a draft or marked ready.
type PRDraftToggledMsg struct {
	pr      domain.PullRequest
	isDraft bool
}

type PRDraftToggleErrorMsg struct {
	pr  domain.PullRequest
	err error
}

// handleToggleDraftKey converts the selected pull request to a draft, or marks a draft ready for
// review; only the author can, so it is limited to the user's own open pull requests.
func handleToggleDraftKey(m Model) (Model, tea.Cmd) {
	selected := m.selectedPR()
	if selected == nil {
		m.statusBar.SetMessage("No PR selected", true)
		return m, nil
	}
	pr := *selected
	if !pr.IsOwnOpen() {
		m.statusBar.SetMessage("Can only change the draft state of your own open PRs", true)
		return m, nil
	}

	provider := m.getProviderForPR(pr)
	if provider == nil {
		m.statusBar.SetMessage("No provider available", true)
		return m, nil
	}

	isDraft := !pr.IsDraft
	logger.Log("UI: Setting PR %s draft=%v", pr.Key(), isDraft)
	m.statusBar.SetMessage(fmt.Sprintf("%s PR #%d...", draftActionText(isDraft), pr.Number), false)
	ctx := m.ctx
	return m, func() tea.Msg {
		if err := provider.SetPullRequestDraft(ctx, pr.Identifier(), isDraft); err != nil {
			return PRDraftToggleErrorMsg{pr: pr, err: err}
		}
		return PRDraftToggledMsg{pr: pr, isDraft: isDraft}
	}
}

func draftActionText(isDraft bool) string {
	if isDraft {
		return "Converting to draft:"
	}
	return "Marking ready for review:"
}

// handlePRDraftToggled updates every view holding the pull request; the cached PR list is dropped
// so the next load does not bring the old state back.
func (m Model) handlePRDraftToggled(msg PRDraftToggledMsg) (Model, tea.Cmd) {
	key := msg.pr.Key()
	m.prCache = nil
	m.prListView.SetDraft(key, msg.isDraft)
	m.prInspect.SetDraft(key, msg.isDraft)
	m.dashboardView.SetPRs(m.prListView.AllPRs())

	state := "ready for review"
	if msg.isDraft {
		state = "a draft"
	}
	m.statusBar.SetMessage(fmt.Sprintf("PR #%d is now %s", msg.pr.Number, state), false)
	return m, clearStatusAfterDelay(draftStatusDelay)
}

func (m Model) handlePRDraftToggleError(msg PRDraftToggleErrorMsg) (Model, tea.Cmd) {
	logger.LogError("UI_SET_PR_DRAFT", msg.pr.Key(), msg.err)
	m.statusBar.SetMessage(fmt.Sprintf("Failed to change draft state of PR #%d: %v", msg.pr.Number, msg.err), true)
	return m, clearStatusAfterDelay(draftErrorStatusDelay)
}
