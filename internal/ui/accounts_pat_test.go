package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/pat"
	"github.com/jaforsgren/LGTMFaster/internal/signin/signintest"
	"github.com/jaforsgren/LGTMFaster/internal/ui/views"
)

const testToken = "ghp_abcdefghijklmnop"

const testPATAccountID = "pat-1"

func patTestAccount() domain.Account {
	return domain.Account{ID: testPATAccountID, Name: "personal", Auth: domain.AuthMethodPAT, Provider: domain.ProviderGitHub, Token: testToken, Username: "octocat"}
}

func typeText(m Model, text string) Model {
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)})
	return updated.(Model)
}

// openAccountsWith starts the app on the saved accounts and opens the accounts view.
func openAccountsWith(t *testing.T, repository *mockRepository, authenticator *signintest.Authenticator) Model {
	t.Helper()
	m := startModel(t, repository, authenticator)
	m, cmd := handleAccountsCommand(m, nil)
	return pump(t, m, cmd)
}

func TestStartup_ConnectsPATAndOAuthAccountsTogether(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	if err := repository.SaveAccount(patTestAccount()); err != nil {
		t.Fatal(err)
	}
	savedAccount(t, repository, authenticator, domain.Account{ID: "oauth-1", Name: "work", Auth: domain.AuthMethodOAuth, Provider: domain.ProviderAzureDevOps, Organization: "contoso"})

	m := startModel(t, repository, authenticator)

	if m.state != ViewDashboard || m.providers["pat-1"] == nil || m.providers["oauth-1"] == nil {
		t.Fatalf("expected both accounts connected on the dashboard, got state %v providers %v", m.state, m.providers)
	}
	if authenticator.Logins() != 0 {
		t.Error("expected no sign-in for saved accounts")
	}
}

func TestStartup_PATWithoutATokenIsUnavailable(t *testing.T) {
	repository := &mockRepository{}
	broken := patTestAccount()
	broken.Token = ""
	if err := repository.SaveAccount(broken); err != nil {
		t.Fatal(err)
	}

	m := startModel(t, repository, signintest.NewAuthenticator())

	if m.accountStatuses["pat-1"] != domain.AccountStatusUnavailable || m.state != ViewLogin {
		t.Errorf("expected the tokenless PAT unavailable and the login screen, got %q in %v", m.accountStatuses["pat-1"], m.state)
	}
}

func TestLogin_AddingAPATSavesItAndOpensThePRs(t *testing.T) {
	repository := &mockRepository{}
	m := startModel(t, repository, signintest.NewAuthenticator())

	m = pressAndPump(t, m, keyEnter)
	m = pressAndPump(t, m, keyDown)
	m = pressAndPump(t, m, keyEnter)
	if !m.loginView.IsEditingPAT() || !m.isInInputMode() {
		t.Fatalf("expected the PAT form as an input mode, got step %v", m.loginView.Step())
	}
	m = typeText(m, "personal")
	m = pressAndPump(t, m, keyToggleSidePane)
	m = typeText(m, testToken)
	m = pressAndPump(t, m, keyEnter)

	accounts, _ := repository.ListAccounts()
	if len(accounts) != 1 || accounts[0].Auth != domain.AuthMethodPAT || accounts[0].Token != testToken || accounts[0].Provider != domain.ProviderGitHub {
		t.Fatalf("expected the GitHub PAT saved, got %+v", accounts)
	}
	if m.state != ViewDashboard || m.providers[accounts[0].ID] == nil {
		t.Errorf("expected the new PAT connected on the dashboard, got state %v", m.state)
	}
}

func TestLogin_IncompletePATFormStaysOpenWithTheProblem(t *testing.T) {
	repository := &mockRepository{}
	m := startModel(t, repository, signintest.NewAuthenticator())
	m = pressAndPump(t, m, keyEnter)
	m = pressAndPump(t, m, keyDown)
	m = pressAndPump(t, m, keyEnter)

	m = pressAndPump(t, m, keyEnter)

	if !m.loginView.IsEditingPAT() || !containsText(m.View(), views.ErrPATNameMissing.Error()) {
		t.Error("expected the form kept open with the missing name named")
	}
	if accounts, _ := repository.ListAccounts(); len(accounts) != 0 {
		t.Errorf("expected nothing saved, got %+v", accounts)
	}
}

func TestLogin_EscFromThePATFormGoesBackToTheMethods(t *testing.T) {
	m := startModel(t, &mockRepository{}, signintest.NewAuthenticator())
	m = pressAndPump(t, m, keyEnter)
	m = pressAndPump(t, m, keyDown)
	m = pressAndPump(t, m, keyEnter)

	m = pressAndPump(t, m, keyEsc)
	if m.loginView.Step() != views.LoginStepChooseMethod {
		t.Fatalf("expected the method menu, got %v", m.loginView.Step())
	}
	m = pressAndPump(t, m, keyEsc)
	if m.loginView.Step() != views.LoginStepChooseProvider {
		t.Errorf("expected the provider menu, got %v", m.loginView.Step())
	}
}

func TestAccounts_EditingAPATReplacesItsTokenAndReconnects(t *testing.T) {
	repository := &mockRepository{}
	if err := repository.SaveAccount(patTestAccount()); err != nil {
		t.Fatal(err)
	}
	m := openAccountsWith(t, repository, signintest.NewAuthenticator())
	before := m.providers["pat-1"]

	m = pressAndPump(t, m, pat.KeyEdit)
	if !m.loginView.IsEditingPAT() || !m.loginView.IsEditingExistingPAT() {
		t.Fatalf("expected the PAT form on the account, got step %v", m.loginView.Step())
	}
	m = pressAndPump(t, m, keyToggleSidePane)
	for range testToken {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
		m = updated.(Model)
	}
	m = typeText(m, "rotated")
	m = pressAndPump(t, m, keyEnter)

	if got, _ := repository.GetAccount("pat-1"); got.Token != "rotated" || !got.IsSelected {
		t.Fatalf("expected the new token on the same, still active account, got %+v", got)
	}
	if m.state != ViewAccounts || m.providers["pat-1"] == nil || m.providers["pat-1"] == before {
		t.Errorf("expected to return to the accounts with the PAT reconnected, got state %v", m.state)
	}
}

func TestAccounts_ReauthenticatingAPATOpensItsForm(t *testing.T) {
	repository := &mockRepository{}
	if err := repository.SaveAccount(patTestAccount()); err != nil {
		t.Fatal(err)
	}
	authenticator := signintest.NewAuthenticator()
	m := openAccountsWith(t, repository, authenticator)

	m = pressAndPump(t, m, keyReauthenticate)

	if !m.loginView.IsEditingExistingPAT() || authenticator.Logins() != 0 {
		t.Error("expected r on a PAT to open its form rather than a browser sign-in")
	}
}

func TestAccounts_EditAndRevealOnlyApplyToPATs(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	savedAccount(t, repository, authenticator, domain.Account{ID: "oauth-1", Name: "work", Auth: domain.AuthMethodOAuth, Provider: domain.ProviderGitHub})
	m := openAccountsWith(t, repository, authenticator)

	m = pressAndPump(t, m, pat.KeyEdit)
	if m.state != ViewAccounts || !strings.Contains(m.statusBar.Message(), "Only a PAT account can be edited") {
		t.Errorf("expected editing an OAuth account refused, got state %v message %q", m.state, m.statusBar.Message())
	}
	m = pressAndPump(t, m, pat.KeyReveal)
	if !strings.Contains(m.statusBar.Message(), revealOnlyPATMessage) {
		t.Errorf("expected revealing an OAuth account refused, got %q", m.statusBar.Message())
	}
}

func TestAccounts_RevealShowsThePATToken(t *testing.T) {
	repository := &mockRepository{}
	if err := repository.SaveAccount(patTestAccount()); err != nil {
		t.Fatal(err)
	}
	m := openAccountsWith(t, repository, signintest.NewAuthenticator())
	if containsText(m.View(), testToken) {
		t.Fatal("expected the token masked at first")
	}

	m = pressAndPump(t, m, pat.KeyReveal)

	if !containsText(m.View(), testToken) {
		t.Error("expected the token revealed")
	}
}

func TestAccounts_DeletingAPATLeavesTheCredentialStoreAlone(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	savedAccount(t, repository, authenticator, domain.Account{ID: "oauth-1", Name: "work", Auth: domain.AuthMethodOAuth, Provider: domain.ProviderGitHub})
	if err := repository.SaveAccount(patTestAccount()); err != nil {
		t.Fatal(err)
	}
	m := openAccountsWith(t, repository, authenticator)
	m.accountsView.SelectAccount("pat-1")

	m = pressAndPump(t, m, pat.KeyDelete)
	if !containsText(m.View(), "Its token is removed from pats.yaml") {
		t.Fatal("expected the PAT delete question")
	}
	m = pressAndPump(t, m, keyConfirm)

	if _, err := repository.GetAccount("pat-1"); err == nil {
		t.Error("expected the PAT deleted")
	}
	if !authenticator.HasCredentials("oauth-1") || m.providers["pat-1"] != nil {
		t.Error("expected the OAuth account's credentials kept and the PAT disconnected")
	}
}

func TestAccounts_SetPrimaryMovesItAcrossKinds(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	if err := repository.SaveAccount(patTestAccount()); err != nil {
		t.Fatal(err)
	}
	savedAccount(t, repository, authenticator, domain.Account{ID: "oauth-1", Name: "work", Auth: domain.AuthMethodOAuth, Provider: domain.ProviderGitHub})
	m := openAccountsWith(t, repository, authenticator)
	m.accountsView.SelectAccount("oauth-1")

	m = pressAndPump(t, m, keySetPrimary)

	if m.primaryAccountID != "oauth-1" {
		t.Errorf("expected the OAuth account primary, got %q", m.primaryAccountID)
	}
	if got, _ := repository.GetAccount("pat-1"); got.IsPrimary {
		t.Error("expected the PAT no longer primary")
	}
}
