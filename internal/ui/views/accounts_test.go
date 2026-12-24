package views

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/pat"
)

const testPATToken = "abcdefghijklmnop"

func testAccounts() []domain.Account {
	return []domain.Account{
		{ID: "a", Name: "work-azure", Auth: domain.AuthMethodOAuth, Provider: domain.ProviderAzureDevOps, Username: "me@contoso.com", Organization: "contoso", IsSelected: true, IsPrimary: true},
		{ID: "b", Name: "personal-github", Auth: domain.AuthMethodPAT, Provider: domain.ProviderGitHub, Token: testPATToken, Username: "octocat"},
	}
}

func accountsView() *AccountsViewModel {
	m := NewAccountsView()
	m.SetSize(160, 20)
	m.SetAccounts(testAccounts(), map[string]domain.AccountStatus{"a": domain.AccountStatusConnected, "b": domain.AccountStatusNeedsSignIn})
	return m
}

func TestAccountsView_ListsBothKindsWithProviderStatusAndActiveMarker(t *testing.T) {
	view := ansi.Strip(accountsView().View())

	for _, expected := range []string{"work-azure (primary)", "Azure DevOps", "OAuth", "contoso / me@contoso.com", "Connected", "GitHub", "PAT " + pat.MaskToken(testPATToken), "Sign-in required", accountActiveIcon, accountInactiveIcon} {
		if !strings.Contains(view, expected) {
			t.Errorf("expected %q in the accounts view:\n%s", expected, view)
		}
	}
	if strings.Contains(view, testPATToken) {
		t.Error("expected the PAT's token masked")
	}
}

func TestAccountsView_RevealShowsThePATTokenUntilTheCursorMoves(t *testing.T) {
	m := accountsView()
	if m.ToggleReveal() {
		t.Error("expected an OAuth account to have no token to reveal")
	}
	m.MoveDown()

	if !m.ToggleReveal() || !strings.Contains(ansi.Strip(m.View()), testPATToken) {
		t.Fatal("expected the PAT's token revealed")
	}
	m.MoveUp()
	if strings.Contains(ansi.Strip(m.View()), testPATToken) {
		t.Error("expected the token masked again after the cursor moved")
	}
}

func TestAccountsView_KeepsTheCursorOnTheSameAccount(t *testing.T) {
	m := accountsView()
	m.MoveDown()

	m.SetAccounts([]domain.Account{testAccounts()[1], testAccounts()[0]}, nil)

	if selected := m.SelectedAccount(); selected == nil || selected.ID != "b" {
		t.Errorf("expected the cursor to stay on b, got %+v", selected)
	}
}

func TestAccountsView_ConfirmationSaysWhatIsRemoved(t *testing.T) {
	m := accountsView()

	if !m.BeginDisconnect() || !strings.Contains(ansi.Strip(m.View()), "Disconnect work-azure?") {
		t.Fatal("expected the disconnect question for the OAuth account")
	}
	if account := m.TakeDisconnect(); account == nil || account.ID != "a" || m.IsConfirmingDisconnect() {
		t.Errorf("expected the confirmed account handed over once, got %+v", account)
	}

	m.MoveDown()
	if !m.BeginDisconnect() || !strings.Contains(ansi.Strip(m.View()), "Delete personal-github? Its token is removed from pats.yaml") {
		t.Error("expected the delete question for the PAT account")
	}
}

func TestAccountsView_EmptyListExplainsHowToAdd(t *testing.T) {
	m := NewAccountsView()
	m.SetSize(120, 20)

	if m.BeginDisconnect() || !strings.Contains(m.View(), accountsEmptyMessage) {
		t.Error("expected the empty view to explain how to add an account")
	}
}
