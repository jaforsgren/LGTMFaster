package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/git"
	"github.com/jaforsgren/LGTMFaster/internal/ui/components"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
)

const (
	linkedTestRepository = "Proj/api"
	linkedTestClone      = "/src/api"
	checkoutHint         = "<" + keyCheckout + "> Checkout branch"
)

var errCheckoutTest = errors.New("fetch refused")

// linkTestModel lists PRs of Proj/api (linked) and Proj/web (not); the first selected is linked.
func linkTestModel(t *testing.T) Model {
	t.Helper()
	m, repository := sortTestModel(t)
	repository.repositoryLinks = []domain.RepositoryLink{{RepoFullName: strings.ToLower(linkedTestRepository), LocalPath: linkedTestClone}}
	m = m.reloadRepositoryLinks()
	m.state = ViewPRList
	m.prListView.SetPRs([]domain.PullRequest{
		{Number: 1, Title: "Linked", SourceBranch: "feature/a", AccountID: testAccountID, Repository: domain.Repo{FullName: linkedTestRepository}},
		{Number: 2, Title: "Unlinked", SourceBranch: "feature/b", AccountID: testAccountID, Repository: domain.Repo{FullName: "Proj/web"}},
	})
	return m
}

// fakeCheckout replaces the git checkout for the test and records what it was asked for.
func fakeCheckout(t *testing.T, result git.CheckoutResult, err error) *[]string {
	t.Helper()
	var calls []string
	original := checkoutPRBranch
	checkoutPRBranch = func(path, branch string) (git.CheckoutResult, error) {
		calls = append(calls, path+":"+branch)
		result.Branch = branch
		return result, err
	}
	t.Cleanup(func() { checkoutPRBranch = original })
	return &calls
}

func finishCheckout(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	if cmd == nil {
		t.Fatal("expected a command")
	}
	next, _ := m.Update(cmd())
	return next.(Model)
}

func TestCheckoutKey_ChecksOutTheSelectedPRInTheList(t *testing.T) {
	m := linkTestModel(t)
	calls := fakeCheckout(t, git.CheckoutResult{Created: true}, nil)

	m, cmd := pressKey(t, m, keyCheckout)
	if !m.checkoutRunning || !strings.Contains(m.statusBar.Message(), "Checking out feature/a") {
		t.Fatalf("expected the checkout started, got %q", m.statusBar.Message())
	}
	m = finishCheckout(t, m, cmd)

	if len(*calls) != 1 || (*calls)[0] != linkedTestClone+":feature/a" {
		t.Errorf("checkouts = %v", *calls)
	}
	if m.checkoutRunning || !strings.Contains(m.statusBar.Message(), "Checked out feature/a") || m.statusBar.IsError() {
		t.Errorf("expected success reported, got %q", m.statusBar.Message())
	}
}

func TestCheckoutKey_ReportsFailure(t *testing.T) {
	m := linkTestModel(t)
	fakeCheckout(t, git.CheckoutResult{}, errCheckoutTest)

	m, cmd := pressKey(t, m, keyCheckout)
	m = finishCheckout(t, m, cmd)

	if !strings.Contains(m.statusBar.Message(), "failed: "+errCheckoutTest.Error()) || !m.statusBar.IsError() {
		t.Errorf("expected the failure reported as an error, got %q", m.statusBar.Message())
	}
	if m.checkoutRunning {
		t.Error("expected the checkout finished")
	}
}

func TestCheckoutKey_ReportsDivergedBranchAsError(t *testing.T) {
	m := linkTestModel(t)
	fakeCheckout(t, git.CheckoutResult{Diverged: true, AheadOfRemote: 1}, nil)

	m, cmd := pressKey(t, m, keyCheckout)
	m = finishCheckout(t, m, cmd)

	if !strings.Contains(m.statusBar.Message(), "diverged") || !m.statusBar.IsError() {
		t.Errorf("expected the divergence flagged, got %q", m.statusBar.Message())
	}
}

func TestCheckoutKey_RefusesUnlinkedRepository(t *testing.T) {
	m := linkTestModel(t)
	calls := fakeCheckout(t, git.CheckoutResult{}, nil)
	m, _ = pressKey(t, m, keyDown)

	m, cmd := pressKey(t, m, keyCheckout)

	if cmd != nil || len(*calls) != 0 {
		t.Error("expected no checkout for an unlinked repository")
	}
	if !strings.Contains(m.statusBar.Message(), "Proj/web is not linked") {
		t.Errorf("got %q", m.statusBar.Message())
	}
}

func TestCheckoutKey_RefusesASecondCheckoutWhileOneRuns(t *testing.T) {
	m := linkTestModel(t)
	calls := fakeCheckout(t, git.CheckoutResult{}, nil)

	m, _ = pressKey(t, m, keyCheckout)
	m, cmd := pressKey(t, m, keyCheckout)

	if cmd != nil || len(*calls) != 0 || m.statusBar.Message() != checkoutRunningMessage {
		t.Errorf("expected the second checkout refused, got %q", m.statusBar.Message())
	}
}

func TestCheckoutKey_WorksOnTheDashboard(t *testing.T) {
	m := linkTestModel(t)
	authored := *m.prListView.GetSelectedPR()
	authored.Category = domain.PRCategoryAuthored
	authored.Status = domain.PRStatusOpen
	m.dashboardView.SetPRs([]domain.PullRequest{authored})
	m.state = ViewDashboard
	calls := fakeCheckout(t, git.CheckoutResult{}, nil)

	m, cmd := pressKey(t, m, keyCheckout)
	finishCheckout(t, m, cmd)

	if len(*calls) != 1 || (*calls)[0] != linkedTestClone+":feature/a" {
		t.Errorf("checkouts = %v", *calls)
	}
}

func TestShortcuts_OfferCheckoutOnlyForALinkedSelection(t *testing.T) {
	m := linkTestModel(t)

	m, _ = pressKey(t, m, keyDown)
	if strings.Contains(m.topBar.View(), checkoutHint) {
		t.Error("expected no checkout hint for an unlinked repository")
	}
	m, _ = pressKey(t, m, keyUpVim)
	if !strings.Contains(m.topBar.View(), checkoutHint) {
		t.Error("expected the checkout hint for a linked repository")
	}
}

func TestPRList_MarksPRsOfLinkedRepositories(t *testing.T) {
	m := linkTestModel(t)

	view := m.prListView.View()
	if !strings.Contains(view, "⌂ Linked") || strings.Contains(view, "⌂ Unlinked") {
		t.Errorf("expected only the linked repository's PR marked:\n%s", view)
	}
}

// fakeCurrentBranch makes every clone report branch as checked out.
func fakeCurrentBranch(t *testing.T, branch string) {
	t.Helper()
	original := currentBranch
	currentBranch = func(string) (string, error) { return branch, nil }
	t.Cleanup(func() { currentBranch = original })
}

func readBranches(t *testing.T, m Model) Model {
	t.Helper()
	cmd := m.readCheckedOutBranches()
	if cmd == nil {
		t.Fatal("expected the branches read")
	}
	next, _ := m.Update(cmd())
	return next.(Model)
}

func TestCheckedOutBranches_MarkThePRWhoseBranchIsCheckedOut(t *testing.T) {
	m := linkTestModel(t)
	fakeCurrentBranch(t, "feature/a")

	m = readBranches(t, m)

	view := m.prListView.View()
	if !strings.Contains(view, "⎇ Linked") || strings.Contains(view, "⌂ Linked") {
		t.Errorf("expected the PR marked as checked out:\n%s", view)
	}
}

func TestCheckedOutBranches_ShowInTheTopBarOfTheInspectedPR(t *testing.T) {
	m := linkTestModel(t)
	pr := *m.prListView.GetSelectedPR()
	m.state = ViewPRInspect
	m.prInspect.SetPR(&pr)
	m.topBar.SetView(components.ViewNamePRInspect)
	m.topBar.SetContext(pr.Repository.FullName, "1")

	fakeCurrentBranch(t, "main")
	m = readBranches(t, m)
	if bar := m.topBar.View(); !strings.Contains(bar, "not checked out") || !strings.Contains(bar, "[main]") {
		t.Errorf("expected not checked out on main, got:\n%s", bar)
	}

	fakeCurrentBranch(t, pr.SourceBranch)
	m = readBranches(t, m)
	if bar := m.topBar.View(); strings.Contains(bar, "not checked out") || !strings.Contains(bar, "checked out") {
		t.Errorf("expected checked out, got:\n%s", bar)
	}
}

func TestOpenFolderKey_OpensTheLinkedClone(t *testing.T) {
	var folders []string
	previous := kit.RevealPath
	kit.RevealPath = func(path string) error {
		folders = append(folders, path)
		return nil
	}
	t.Cleanup(func() { kit.RevealPath = previous })
	m := linkTestModel(t)

	pressKey(t, m, keyOpenLocation)

	if len(folders) != 1 || folders[0] != linkedTestClone {
		t.Errorf("expected %s opened, got %v", linkedTestClone, folders)
	}
}
