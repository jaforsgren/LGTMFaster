package views

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

func testAccounts() []domain.Account {
	return []domain.Account{
		{ID: "a", Name: "work-azure", Provider: domain.ProviderAzureDevOps, Username: "me@contoso.com", Organization: "contoso", IsSelected: true, IsPrimary: true},
		{ID: "b", Name: "personal-github", Provider: domain.ProviderGitHub, Username: "octocat"},
	}
}

func TestAccountsView_ListsProviderStatusAndActiveMarker(t *testing.T) {
	m := NewAccountsView()
	m.SetSize(120, 20)
	m.SetAccounts(testAccounts(), map[string]domain.AccountStatus{"a": domain.AccountStatusConnected, "b": domain.AccountStatusNeedsSignIn})

	view := ansi.Strip(m.View())
	for _, expected := range []string{"work-azure (primary)", "Azure DevOps", "contoso / me@contoso.com", "Connected", "GitHub", "Sign-in required", accountActiveIcon, accountInactiveIcon} {
		if !strings.Contains(view, expected) {
			t.Errorf("expected %q in the accounts view", expected)
		}
	}
}

func TestAccountsView_KeepsTheCursorOnTheSameAccount(t *testing.T) {
	m := NewAccountsView()
	m.SetSize(120, 20)
	m.SetAccounts(testAccounts(), nil)
	m.MoveDown()

	reordered := []domain.Account{testAccounts()[1], testAccounts()[0]}
	m.SetAccounts(reordered, nil)

	if selected := m.SelectedAccount(); selected == nil || selected.ID != "b" {
		t.Errorf("expected the cursor to stay on b, got %+v", selected)
	}
}

func TestAccountsView_DisconnectConfirmation(t *testing.T) {
	m := NewAccountsView()
	m.SetSize(120, 20)
	m.SetAccounts(testAccounts(), nil)

	if !m.BeginDisconnect() || !strings.Contains(ansi.Strip(m.View()), "Disconnect work-azure?") {
		t.Fatal("expected the disconnect question for the selected account")
	}
	if account := m.TakeDisconnect(); account == nil || account.ID != "a" || m.IsConfirmingDisconnect() {
		t.Errorf("expected the confirmed account handed over once, got %+v", account)
	}
}

func TestAccountsView_EmptyListExplainsHowToAdd(t *testing.T) {
	m := NewAccountsView()
	m.SetSize(120, 20)

	if m.BeginDisconnect() || !strings.Contains(m.View(), accountsEmptyMessage) {
		t.Error("expected the empty view to explain how to add an account")
	}
}
