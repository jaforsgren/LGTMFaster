package views

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/pat"
)

const testPATToken = "abcdefghijklmnop"

func patsView(pats ...domain.PAT) *PATsViewModel {
	view := NewPATsView()
	view.SetSize(120, 20)
	view.SetPATs(pats)
	return view
}

func TestPATsView_RowsMatchTheSharedManagerShape(t *testing.T) {
	work := domain.PAT{ID: "1", Name: "work", Token: testPATToken, Provider: domain.ProviderAzureDevOps, Organization: "org", Username: "me", IsSelected: true, IsPrimary: true}
	view := patsView(work)

	rendered := view.View()
	want := pat.NewRow(patEntry(work), true, true, false)
	for _, cell := range []string{want.Marker, strings.TrimSpace(want.Name), want.Detail, want.Token} {
		if !strings.Contains(rendered, cell) {
			t.Errorf("view lacks %q:\n%s", cell, rendered)
		}
	}
	if strings.Contains(rendered, testPATToken) || !strings.Contains(rendered, pat.ManagerTitle) {
		t.Errorf("want a titled list with the token masked:\n%s", rendered)
	}
}

func TestPATsView_RevealShowsTheSelectedTokenUntilTheCursorMoves(t *testing.T) {
	view := patsView(domain.PAT{ID: "1", Name: "work", Token: testPATToken}, domain.PAT{ID: "2", Name: "home", Token: "zyxwvutsrqponmlk"})

	view.ToggleReveal()
	if !strings.Contains(view.View(), testPATToken) {
		t.Fatal("token hidden after reveal")
	}

	view.Update(tea.KeyMsg{Type: tea.KeyDown})
	if strings.Contains(view.View(), testPATToken) {
		t.Error("token still shown after moving to another PAT")
	}

	view.ToggleReveal()
	view.ToggleReveal()
	if strings.Contains(view.View(), "zyxwvutsrqponmlk") {
		t.Error("a second reveal should hide the token again")
	}
}

func TestPATsView_EmptyShowsTheSharedMessage(t *testing.T) {
	if rendered := patsView().View(); !strings.Contains(rendered, pat.EmptyMessage) {
		t.Errorf("empty view = %q", rendered)
	}
}
