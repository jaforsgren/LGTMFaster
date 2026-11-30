package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/johanforsgren/lgtmfaster/internal/domain"
	"github.com/johanforsgren/lgtmfaster/internal/git"
	"github.com/johanforsgren/lgtmfaster/internal/logger"
	"github.com/johanforsgren/lgtmfaster/internal/repolink"
	"github.com/johanforsgren/lgtmfaster/internal/ui/views"
)

const (
	noPRSelectedMessage    = "No PR selected"
	checkoutRunningMessage = "A checkout is still running"
	repoLinksLogOperation  = "REPO_LINKS"
	checkoutLogOperation   = "CHECKOUT"
	notLinkedMessageFormat = "%s is not linked to a local clone; press %s to link it"
	checkoutStartFormat    = "Checking out %s in %s..."
	// The clone's path comes last, so a narrow status bar cuts it rather than the outcome; :logs
	// holds everything.
	checkoutSucceededFormat = "%s (in %s)"
	checkoutFailedFormat    = "Checkout of %s failed: %v (in %s; see :logs)"
)

// checkoutPRBranch is a variable so the tests can check out without a real clone.
var checkoutPRBranch = git.CheckoutPRBranch

// CheckoutFinishedMsg carries the outcome of checking out a pull request's branch in its clone.
type CheckoutFinishedMsg struct {
	link   domain.RepositoryLink
	result git.CheckoutResult
	err    error
}

// reloadRepositoryLinks re-reads the links and hands them to the views that mark linked PRs.
func (m Model) reloadRepositoryLinks() Model {
	links, err := m.repository.ListRepositoryLinks()
	if err != nil {
		logger.LogError(repoLinksLogOperation, "config", err)
		m.statusBar.SetMessage(fmt.Sprintf("Failed to load repository links: %v", err), true)
		return m
	}
	m.repoLinks = views.NewRepositoryLinks(links)
	m.prListView.SetRepositoryLinks(m.repoLinks)
	m.dashboardView.SetRepositoryLinks(m.repoLinks)
	return m
}

// selectedRepoLink is the selected pull request and its repository's link, or why there is none.
func (m Model) selectedRepoLink() (*domain.PullRequest, domain.RepositoryLink, bool) {
	pr := m.selectedPR()
	if pr == nil {
		m.statusBar.SetMessage(noPRSelectedMessage, true)
		return nil, domain.RepositoryLink{}, false
	}
	link, ok := m.repoLinks.For(pr)
	if !ok {
		m.statusBar.SetMessage(fmt.Sprintf(notLinkedMessageFormat, pr.Repository.FullName, keyLinkRepo), true)
	}
	return pr, link, ok
}

// openLinkDialog asks for the clone of the selected pull request's repository, starting from path
// or else from the folder it is linked to now.
func (m Model) openLinkDialog(path string) Model {
	pr := m.selectedPR()
	if pr == nil {
		m.statusBar.SetMessage(noPRSelectedMessage, true)
		return m
	}
	if link, linked := m.repoLinks.For(pr); linked && path == "" {
		path = link.LocalPath
	}
	if path == "" {
		m.repoLinkView.Activate(pr.Repository.FullName)
		return m
	}
	m.repoLinkView.ActivateWithPath(pr.Repository.FullName, path)
	return m
}

func (m Model) confirmRepoLink() (Model, tea.Cmd) {
	if !m.repoLinkView.IsValidRepo() {
		m.statusBar.SetMessage("Invalid path: not a git repository", true)
		return m, nil
	}
	link, err := repolink.Link(m.repository, m.repoLinkView.GetRepoFullName(), m.repoLinkView.GetValidatedPath())
	if err != nil {
		m.statusBar.SetMessage(fmt.Sprintf("Link failed: %v", err), true)
		return m, nil
	}
	m.repoLinkView.Deactivate()
	m = m.reloadRepositoryLinks()
	m.updateLinkedRepoInfo(m.prInspect.GetPR())
	m.statusBar.SetMessage(fmt.Sprintf("Linked %s to %s", link.RepoFullName, link.LocalPath), false)
	return m, nil
}

// checkoutSelectedPR checks out the selected pull request's source branch in its linked clone,
// in the background since it fetches from origin.
func (m Model) checkoutSelectedPR() (Model, tea.Cmd) {
	if m.checkoutRunning {
		m.statusBar.SetMessage(checkoutRunningMessage, true)
		return m, nil
	}
	pr, link, ok := m.selectedRepoLink()
	if !ok {
		return m, nil
	}
	branch := pr.SourceBranch
	m.checkoutRunning = true
	m.statusBar.SetMessage(fmt.Sprintf(checkoutStartFormat, branch, link.LocalPath), false)
	logger.Log("UI: checking out %s of #%d in %s", branch, pr.Number, link.LocalPath)
	return m, func() tea.Msg {
		result, err := checkoutPRBranch(link.LocalPath, branch)
		return CheckoutFinishedMsg{link: link, result: result, err: err}
	}
}

func (m Model) handleCheckoutFinished(msg CheckoutFinishedMsg) Model {
	m.checkoutRunning = false
	if msg.err != nil {
		logger.LogError(checkoutLogOperation, msg.link.LocalPath, msg.err)
		m.statusBar.SetMessage(fmt.Sprintf(checkoutFailedFormat, msg.result.Branch, msg.err, msg.link.LocalPath), true)
		return m
	}
	logger.Log("UI: %s in %s", msg.result.Summary(), msg.link.LocalPath)
	// A diverged branch is checked out but not up to date, which the user has to sort out.
	m.statusBar.SetMessage(fmt.Sprintf(checkoutSucceededFormat, msg.result.Summary(), msg.link.LocalPath), msg.result.Diverged)
	if m.state == ViewPRInspect {
		m.updateLinkedRepoInfo(m.prInspect.GetPR())
	}
	return m
}

func (m Model) pullSelectedPR() Model {
	_, link, ok := m.selectedRepoLink()
	if !ok {
		return m
	}
	if err := git.Pull(link.LocalPath); err != nil {
		logger.LogError("PULL", link.LocalPath, err)
		m.statusBar.SetMessage(fmt.Sprintf("Pull in %s failed: %v", link.LocalPath, err), true)
		return m
	}
	m.statusBar.SetMessage(fmt.Sprintf("Pulled latest changes in %s", link.LocalPath), false)
	return m
}

func (m Model) openSelectedRepoFolder() Model {
	_, link, ok := m.selectedRepoLink()
	if !ok {
		return m
	}
	if err := openFolder(link.LocalPath); err != nil {
		m.statusBar.SetMessage(fmt.Sprintf("Failed to open folder: %v", err), true)
		return m
	}
	m.statusBar.SetMessage(fmt.Sprintf("Opened %s", link.LocalPath), false)
	return m
}

// updateLinkedRepoInfo shows the inspected pull request's clone and its checked out branch in the
// top bar.
func (m Model) updateLinkedRepoInfo(pr *domain.PullRequest) {
	link, ok := m.repoLinks.For(pr)
	if !ok {
		m.topBar.ClearLinkedRepo()
		return
	}
	status, err := git.GetRepoStatus(link.LocalPath)
	if err != nil {
		m.topBar.SetLinkedRepo(link.LocalPath, "")
		return
	}
	m.topBar.SetLinkedRepo(link.LocalPath, status.CurrentBranch)
}
