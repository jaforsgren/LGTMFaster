package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
)

const toggleDraftHint = "<" + keyToggleDraft + "> Toggle draft"

var errDraftTest = errors.New("not allowed")

// draftTestModel lists one of the user's open PRs (selected first) and someone else's.
func draftTestModel(t *testing.T, provider *mockProvider) Model {
	t.Helper()
	m := newPRTestModel(t, provider)
	m.repository = &mockRepository{}
	m.state = ViewPRList
	m.prListView.SetPRs([]domain.PullRequest{
		{Number: 1, Title: "Mine", Category: domain.PRCategoryAuthored, Status: domain.PRStatusOpen, AccountID: testAccountID, Repository: domain.Repo{FullName: "Proj/api"}},
		{Number: 2, Title: "Theirs", Category: domain.PRCategoryAssigned, Status: domain.PRStatusOpen, AccountID: testAccountID, Repository: domain.Repo{FullName: "Proj/web"}},
	})
	return m
}

func TestShortcuts_OfferToggleDraftOnlyForOwnOpenPRs(t *testing.T) {
	m := draftTestModel(t, &mockProvider{})

	m, _ = pressKey(t, m, keyDownVim)
	m, _ = pressKey(t, m, keyUpVim)
	if !strings.Contains(m.topBar.View(), toggleDraftHint) {
		t.Error("expected the toggle draft hint for the user's own PR")
	}
	m, _ = pressKey(t, m, keyDownVim)
	if strings.Contains(m.topBar.View(), toggleDraftHint) {
		t.Error("expected no toggle draft hint for someone else's PR")
	}
}

func TestShortcuts_ToggleDraftInEveryPRView(t *testing.T) {
	var toggleDraft *KeyBinding
	for _, kb := range NewCommandRegistry().keyBindings {
		if kb.Description == "Toggle draft" {
			toggleDraft = kb
		}
	}
	if toggleDraft == nil || toggleDraft.Available == nil {
		t.Fatal("expected a toggle draft binding listed only for own open PRs")
	}
	for _, state := range []ViewState{ViewPRList, ViewDashboard, ViewPRInspect} {
		if !isInViews(state, toggleDraft.AvailableIn) {
			t.Errorf("expected the toggle draft shortcut in view %v", state)
		}
		if containsShortcut(shortcutsIn(t, state), "Toggle draft") {
			t.Errorf("expected no toggle draft shortcut in view %v without an own open PR", state)
		}
	}
}

func TestToggleDraftKey_ConvertsOwnPRToDraftAndBack(t *testing.T) {
	provider := &mockProvider{}
	m := draftTestModel(t, provider)

	m, cmd := pressKey(t, m, keyToggleDraft)
	m = applyDraftToggle(t, m, cmd)
	if !m.prListView.GetSelectedPR().IsDraft {
		t.Fatalf("expected the PR to be a draft, status %q", m.statusBar.Message())
	}
	if !strings.Contains(m.dashboardView.View(), "[draft]") {
		t.Error("expected the dashboard to show the PR as a draft")
	}

	m, cmd = pressKey(t, m, keyToggleDraft)
	m = applyDraftToggle(t, m, cmd)
	if m.prListView.GetSelectedPR().IsDraft {
		t.Error("expected the PR to be ready for review again")
	}
	if len(provider.draftCalls) != 2 || !provider.draftCalls[0] || provider.draftCalls[1] {
		t.Errorf("draft calls = %v, expected [true false]", provider.draftCalls)
	}
}

func TestToggleDraftKey_UpdatesTheInspectedPR(t *testing.T) {
	m := draftTestModel(t, &mockProvider{})
	mine := *m.prListView.GetSelectedPR()
	m.prInspect.SetPR(&mine)
	m.state = ViewPRInspect

	m, cmd := pressKey(t, m, keyToggleDraft)
	m = applyDraftToggle(t, m, cmd)

	if !m.prInspect.GetPR().IsDraft {
		t.Error("expected the inspected PR to be a draft")
	}
}

func TestToggleDraftKey_RefusesOtherPeoplesPRs(t *testing.T) {
	provider := &mockProvider{}
	m := draftTestModel(t, provider)
	m, _ = pressKey(t, m, keyDownVim)

	m, cmd := pressKey(t, m, keyToggleDraft)

	if cmd != nil || len(provider.draftCalls) != 0 || !m.statusBar.IsError() {
		t.Errorf("expected the toggle refused, got %q", m.statusBar.Message())
	}
}

func TestToggleDraftKey_ReportsFailureAndKeepsTheState(t *testing.T) {
	m := draftTestModel(t, &mockProvider{draftErr: errDraftTest})

	m, cmd := pressKey(t, m, keyToggleDraft)
	m = applyDraftToggle(t, m, cmd)

	if m.prListView.GetSelectedPR().IsDraft {
		t.Error("expected the PR to stay ready for review")
	}
	if !m.statusBar.IsError() || !strings.Contains(m.statusBar.Message(), errDraftTest.Error()) {
		t.Errorf("expected the error in the status bar, got %q", m.statusBar.Message())
	}
}

// applyDraftToggle runs the toggle's provider call and hands its result to the model.
func applyDraftToggle(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	if cmd == nil {
		t.Fatal("expected a command")
	}
	next, _ := m.Update(cmd())
	return next.(Model)
}
