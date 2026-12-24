package ui

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/jaforsgren/LGTMFaster/internal/auth"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/pat"
	"github.com/jaforsgren/LGTMFaster/internal/signin/signintest"
	"github.com/jaforsgren/LGTMFaster/internal/ui/views"
)

// collectWait is how long a command gets to produce its message; timers such as status clearing,
// spinners and auto-refresh ticks take longer and are left out.
const collectWait = 50 * time.Millisecond

// fakeProviderFactory gives every account its own mock provider.
type fakeProviderFactory struct {
	organizations []string
	orgErr        error
}

func (f fakeProviderFactory) NewProvider(context.Context, domain.Account, auth.Credentials) (domain.Provider, error) {
	return &mockProvider{}, nil
}

func (f fakeProviderFactory) ListOrganizations(context.Context, *http.Client) ([]string, error) {
	return f.organizations, f.orgErr
}

func newAccountsTestModel(t *testing.T, repository *mockRepository, authenticator *signintest.Authenticator) Model {
	t.Helper()
	m := NewModel(repository, authenticator)
	m.providerFactory = fakeProviderFactory{organizations: []string{"contoso", "fabrikam"}}
	updated, _ := m.Update(tea.WindowSizeMsg{Width: layoutTestWidth, Height: layoutTestHeight})
	return updated.(Model)
}

// containsText looks for text in a rendered view, ignoring styling.
func containsText(view, text string) bool {
	return strings.Contains(ansi.Strip(view), text)
}

func collectMsgs(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()
	select {
	case msg := <-done:
		if batch, ok := msg.(tea.BatchMsg); ok {
			var msgs []tea.Msg
			for _, c := range batch {
				msgs = append(msgs, collectMsgs(c)...)
			}
			return msgs
		}
		if msg == nil {
			return nil
		}
		return []tea.Msg{msg}
	case <-time.After(collectWait):
		return nil
	}
}

func removeCredentials(t *testing.T, authenticator *signintest.Authenticator, accountID string) {
	t.Helper()
	if err := authenticator.RemoveCredentials(accountID); err != nil {
		t.Fatalf("RemoveCredentials failed: %v", err)
	}
}

// pump feeds the account and login messages cmd produces back into the model until none are left.
func pump(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	for _, msg := range collectMsgs(cmd) {
		switch msg.(type) {
		case AccountsLoadedMsg, AccountConnectedMsg, LoginStartedMsg, LoginCompletedMsg, OrganizationsLoadedMsg:
			updated, next := m.Update(msg)
			m = pump(t, updated.(Model), next)
		}
	}
	return m
}

func startModel(t *testing.T, repository *mockRepository, authenticator *signintest.Authenticator) Model {
	t.Helper()
	m := newAccountsTestModel(t, repository, authenticator)
	return pump(t, m, m.Init())
}

func savedAccount(t *testing.T, repository *mockRepository, authenticator *signintest.Authenticator, account domain.Account) {
	t.Helper()
	if err := repository.SaveAccount(account); err != nil {
		t.Fatalf("SaveAccount failed: %v", err)
	}
	authenticator.Store(account.ID)
}

// pressAndPump presses key and runs the account and login messages it leads to.
func pressAndPump(t *testing.T, m Model, key string) Model {
	t.Helper()
	m, cmd := pressKey(t, m, key)
	return pump(t, m, cmd)
}

// signInWithBrowser picks the provider under the cursor and the browser sign-in method.
func signInWithBrowser(t *testing.T, m Model) Model {
	t.Helper()
	m = pressAndPump(t, m, keyEnter)
	if m.loginView.Step() != views.LoginStepChooseMethod {
		t.Fatalf("expected the method menu, got step %v", m.loginView.Step())
	}
	return pressAndPump(t, m, keyEnter)
}

func TestFirstLaunch_WithoutAccountsOpensTheWelcomeScreen(t *testing.T) {
	m := startModel(t, &mockRepository{}, signintest.NewAuthenticator())

	if m.state != ViewLogin || !m.loginView.IsWelcome() || m.loginView.Step() != views.LoginStepChooseProvider {
		t.Fatalf("expected the welcome login screen, got state %v step %v", m.state, m.loginView.Step())
	}
	if m.loginView.SelectedChoice() != views.LoginChoiceGitHub {
		t.Error("expected Login with GitHub first")
	}
}

func TestLogin_GitHubCreatesAnActivePrimaryAccountAndOpensThePRs(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	m := startModel(t, repository, authenticator)

	m = signInWithBrowser(t, m)

	accounts, _ := repository.ListAccounts()
	if len(accounts) != 1 {
		t.Fatalf("expected one account, got %+v", accounts)
	}
	account := accounts[0]
	if account.Provider != domain.ProviderGitHub || account.Username != "octocat" || !account.IsSelected || !account.IsPrimary {
		t.Errorf("expected an active primary GitHub account, got %+v", account)
	}
	if m.state != ViewDashboard || m.providers[account.ID] == nil {
		t.Errorf("expected the dashboard with the account connected, got state %v", m.state)
	}
	if m.accountStatuses[account.ID] != domain.AccountStatusConnected {
		t.Errorf("expected the account connected, got %q", m.accountStatuses[account.ID])
	}
}

func TestLogin_ShowsTheDeviceCodeWhileWaiting(t *testing.T) {
	authenticator := signintest.NewAuthenticator()
	authenticator.SetBlock(true)
	m := startModel(t, &mockRepository{}, authenticator)

	m = pressAndPump(t, m, keyEnter)
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	for _, msg := range collectMsgs(cmd) {
		if started, ok := msg.(LoginStartedMsg); ok {
			updated, _ = m.Update(started)
			m = updated.(Model)
		}
	}

	if m.loginView.Step() != views.LoginStepAuthorizing {
		t.Fatalf("expected the device code step, got %v", m.loginView.Step())
	}
	view := m.View()
	if !containsText(view, signintest.VerificationURL) || !containsText(view, signintest.UserCode) {
		t.Error("expected the verification URL and code on screen")
	}
	m.cancelLogin()
}

func TestLogin_CancelReturnsToTheMenuAndIgnoresTheAbandonedSignIn(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	authenticator.SetBlock(true)
	m := startModel(t, repository, authenticator)

	m = pressAndPump(t, m, keyEnter)
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	var started LoginStartedMsg
	for _, msg := range collectMsgs(cmd) {
		if s, ok := msg.(LoginStartedMsg); ok {
			started = s
		}
	}
	updated, waitCmd := m.Update(started)
	m = updated.(Model)
	accountID := m.login.accountID

	m = pressAndPump(t, m, keyEsc)
	if m.state != ViewLogin || m.loginView.Step() != views.LoginStepChooseProvider || m.login != nil {
		t.Fatalf("expected the provider menu after cancelling, got step %v", m.loginView.Step())
	}

	m = pump(t, m, waitCmd)
	updated, _ = m.Update(LoginCompletedMsg{generation: started.generation, accountID: accountID, identity: auth.Identity{Username: "late"}})
	m = updated.(Model)

	if accounts, _ := repository.ListAccounts(); len(accounts) != 0 {
		t.Errorf("expected no account from the cancelled sign-in, got %+v", accounts)
	}
	if m.state != ViewLogin || m.loginView.Step() != views.LoginStepChooseProvider {
		t.Errorf("expected to stay on the menu, got state %v step %v", m.state, m.loginView.Step())
	}
}

func TestLogin_FailureShowsTheErrorAndRetries(t *testing.T) {
	authenticator := signintest.NewAuthenticator()
	authenticator.SetLoginErr(auth.ErrLoginDenied)
	m := startModel(t, &mockRepository{}, authenticator)

	m = signInWithBrowser(t, m)
	if m.loginView.Step() != views.LoginStepFailed || !containsText(m.View(), "denied") {
		t.Fatalf("expected the denial on screen, got step %v", m.loginView.Step())
	}

	authenticator.SetLoginErr(nil)
	m = pressAndPump(t, m, keyEnter)

	if m.state != ViewDashboard {
		t.Errorf("expected the retry to sign in, got state %v", m.state)
	}
}

func TestLogin_AzureDevOpsCreatesAnIndependentAccountPerOrganization(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	m := startModel(t, repository, authenticator)

	m = pressAndPump(t, m, keyDown)
	m = signInWithBrowser(t, m)
	if m.loginView.Step() != views.LoginStepChooseOrganizations {
		t.Fatalf("expected the organization picker, got %v", m.loginView.Step())
	}
	m = pressAndPump(t, m, keySpace)
	m = pressAndPump(t, m, keyDown)
	m = pressAndPump(t, m, keySpace)
	m = pressAndPump(t, m, keyEnter)

	accounts, _ := repository.ListAccounts()
	if len(accounts) != 2 || accounts[0].Organization != "contoso" || accounts[1].Organization != "fabrikam" {
		t.Fatalf("expected an account per organization, got %+v", accounts)
	}
	if accounts[0].ID == accounts[1].ID || accounts[0].TenantID != "tenant-1" {
		t.Errorf("expected distinct accounts in the signed-in tenant, got %+v", accounts)
	}
	for _, account := range accounts {
		if !authenticator.HasCredentials(account.ID) || m.providers[account.ID] == nil {
			t.Errorf("expected %s to have its own credentials and provider", account.Name)
		}
	}
	if m.providers[accounts[0].ID] == m.providers[accounts[1].ID] {
		t.Error("expected each organization to get its own provider")
	}

	removeCredentials(t, authenticator, accounts[0].ID)
	if !authenticator.HasCredentials(accounts[1].ID) {
		t.Error("expected removing one account's credentials to leave the other's")
	}
}

func TestLogin_AzureDevOpsWithoutOrganizationsAsksForTheName(t *testing.T) {
	repository := &mockRepository{}
	m := newAccountsTestModel(t, repository, signintest.NewAuthenticator())
	m.providerFactory = fakeProviderFactory{orgErr: errors.New("profile unavailable")}
	m = pump(t, m, m.Init())

	m = pressAndPump(t, m, keyDown)
	m = signInWithBrowser(t, m)
	if !m.loginView.IsTypingOrganization() {
		t.Fatal("expected a text input for the organization name")
	}
	for _, r := range "contoso" {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}
	m = pressAndPump(t, m, keyEnter)

	accounts, _ := repository.ListAccounts()
	if len(accounts) != 1 || accounts[0].Organization != "contoso" {
		t.Errorf("expected the typed organization, got %+v", accounts)
	}
}

func TestLogin_CancellingTheOrganizationPickerDiscardsTheSignIn(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	m := startModel(t, repository, authenticator)

	m = pressAndPump(t, m, keyDown)
	m = signInWithBrowser(t, m)
	accountID := m.login.accountID
	m = pressAndPump(t, m, keyEsc)

	if authenticator.HasCredentials(accountID) {
		t.Error("expected the unconfirmed sign-in's credentials removed")
	}
	if accounts, _ := repository.ListAccounts(); len(accounts) != 0 {
		t.Errorf("expected no accounts, got %+v", accounts)
	}
}

func TestLogin_SameUserAgainReusesTheAccount(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	savedAccount(t, repository, authenticator, domain.Account{Auth: domain.AuthMethodOAuth, ID: "existing", Name: "octocat", Provider: domain.ProviderGitHub, Username: "octocat"})
	m := startModel(t, repository, authenticator)

	m, cmd := handleLoginCommand(m, []string{"github"})
	newAccountID := m.login.accountID
	m = pump(t, m, cmd)

	if authenticator.HasCredentials(newAccountID) || !authenticator.HasCredentials("existing") {
		t.Error("expected the new sign-in's credentials moved to the existing account")
	}
	if accounts, _ := repository.ListAccounts(); len(accounts) != 1 || accounts[0].ID != "existing" {
		t.Errorf("expected the existing account reused, got %+v", accounts)
	}
}

func TestStartup_RestoresSavedAccountsWithoutSigningIn(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	savedAccount(t, repository, authenticator, domain.Account{Auth: domain.AuthMethodOAuth, ID: "gh", Name: "gh", Provider: domain.ProviderGitHub, Username: "octocat"})

	m := startModel(t, repository, authenticator)

	if m.state != ViewDashboard || m.providers["gh"] == nil {
		t.Fatalf("expected the dashboard with the restored account, got state %v", m.state)
	}
	if authenticator.Logins() != 0 {
		t.Error("expected no interactive sign-in on restart")
	}
}

func TestStartup_ConnectsGitHubAndAzureDevOpsAccountsTogether(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	for _, account := range []domain.Account{
		{Auth: domain.AuthMethodOAuth, ID: "gh-personal", Name: "personal", Provider: domain.ProviderGitHub, Username: "me"},
		{Auth: domain.AuthMethodOAuth, ID: "gh-work", Name: "work", Provider: domain.ProviderGitHub, Username: "me-work"},
		{Auth: domain.AuthMethodOAuth, ID: "ado-contoso", Name: "contoso", Provider: domain.ProviderAzureDevOps, Username: "me@contoso.com", Organization: "contoso"},
	} {
		savedAccount(t, repository, authenticator, account)
	}

	m := startModel(t, repository, authenticator)

	if len(m.providers) != 3 {
		t.Fatalf("expected all three accounts active, got %d", len(m.providers))
	}
	if m.primaryAccountID != "gh-personal" {
		t.Errorf("expected the first account primary, got %q", m.primaryAccountID)
	}
}

func TestStartup_OneFailedAccountDoesNotBlockTheOthers(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	savedAccount(t, repository, authenticator, domain.Account{Auth: domain.AuthMethodOAuth, ID: "ok", Name: "ok", Provider: domain.ProviderGitHub})
	savedAccount(t, repository, authenticator, domain.Account{Auth: domain.AuthMethodOAuth, ID: "down", Name: "down", Provider: domain.ProviderAzureDevOps})
	authenticator.SetConnectErr("down", errors.New("dial tcp: connection refused"))

	m := startModel(t, repository, authenticator)

	if m.state != ViewDashboard || m.providers["ok"] == nil || m.providers["down"] != nil {
		t.Fatalf("expected the dashboard with only the working account, got state %v providers %v", m.state, m.providers)
	}
	if m.accountStatuses["down"] != domain.AccountStatusUnavailable {
		t.Errorf("expected the failed account unavailable, got %q", m.accountStatuses["down"])
	}
}

func TestStartup_RevokedCredentialsAskToSignInAgain(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	savedAccount(t, repository, authenticator, domain.Account{Auth: domain.AuthMethodOAuth, ID: "revoked", Name: "revoked", Provider: domain.ProviderGitHub})
	removeCredentials(t, authenticator, "revoked")

	m := startModel(t, repository, authenticator)

	if m.state != ViewLogin || m.accountStatuses["revoked"] != domain.AccountStatusNeedsSignIn {
		t.Fatalf("expected the login screen asking to sign in again, got state %v status %q", m.state, m.accountStatuses["revoked"])
	}
	if !containsText(m.View(), "Manage accounts") {
		t.Error("expected a way to the accounts view to reauthenticate")
	}
}

func TestReauthenticate_KeepsTheAccountAndReconnectsIt(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	savedAccount(t, repository, authenticator, domain.Account{Auth: domain.AuthMethodOAuth, ID: "revoked", Name: "revoked", Provider: domain.ProviderGitHub, Username: "octocat"})
	savedAccount(t, repository, authenticator, domain.Account{Auth: domain.AuthMethodOAuth, ID: "healthy", Name: "healthy", Provider: domain.ProviderAzureDevOps, Username: "me"})
	removeCredentials(t, authenticator, "revoked")
	m := startModel(t, repository, authenticator)

	m = m.openAccounts()
	m = pressAndPump(t, m, keyReauthenticate)

	if m.state != ViewAccounts {
		t.Fatalf("expected to return to the accounts view, got %v", m.state)
	}
	if m.accountStatuses["revoked"] != domain.AccountStatusConnected || m.providers["revoked"] == nil {
		t.Errorf("expected the account connected again, got %q", m.accountStatuses["revoked"])
	}
	if accounts, _ := repository.ListAccounts(); len(accounts) != 2 {
		t.Errorf("expected no new account, got %+v", accounts)
	}
}

func TestSessionRejectedMidSession_MarksTheAccountForSignIn(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	savedAccount(t, repository, authenticator, domain.Account{Auth: domain.AuthMethodOAuth, ID: "a", Name: "a", Provider: domain.ProviderGitHub})
	savedAccount(t, repository, authenticator, domain.Account{Auth: domain.AuthMethodOAuth, ID: "b", Name: "b", Provider: domain.ProviderGitHub})
	m := startModel(t, repository, authenticator)

	rejected := auth.NewSession("a", rejectingTokenSource{})
	if _, err := rejected.Token(context.Background()); !auth.IsSignInRequired(err) {
		t.Fatalf("expected the session rejected, got %v", err)
	}
	connections := map[string]*accountConnection{"a": {credentials: rejected, provider: &mockProvider{}}, "b": m.connections["b"]}
	m.connections = connections

	updated, _ := m.Update(statusClearMsg{})
	m = updated.(Model)

	if m.accountStatuses["a"] != domain.AccountStatusNeedsSignIn || m.providers["a"] != nil {
		t.Errorf("expected account a to need sign-in, got %q", m.accountStatuses["a"])
	}
	if m.providers["b"] == nil {
		t.Error("expected account b to keep working")
	}
}

type rejectingTokenSource struct{}

func (rejectingTokenSource) Token(context.Context) (auth.Token, error) {
	return auth.Token{}, auth.ErrSignInRequired
}

func TestDisconnect_RequiresConfirmationAndRemovesCredentials(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	savedAccount(t, repository, authenticator, domain.Account{Auth: domain.AuthMethodOAuth, ID: "a", Name: "a", Provider: domain.ProviderGitHub})
	savedAccount(t, repository, authenticator, domain.Account{Auth: domain.AuthMethodOAuth, ID: "b", Name: "b", Provider: domain.ProviderGitHub})
	m := startModel(t, repository, authenticator)
	m = m.openAccounts()

	m = pressAndPump(t, m, keyDisconnect)
	if !m.accountsView.IsConfirmingDisconnect() {
		t.Fatal("expected a confirmation before disconnecting")
	}
	m = pressAndPump(t, m, keyDecline)
	if accounts, _ := repository.ListAccounts(); len(accounts) != 2 {
		t.Fatal("expected n to keep the account")
	}

	m = pressAndPump(t, m, keyDisconnect)
	m = pressAndPump(t, m, keyConfirm)

	if accounts, _ := repository.ListAccounts(); len(accounts) != 1 || accounts[0].ID != "b" {
		t.Errorf("expected only b left, got %+v", accounts)
	}
	if authenticator.HasCredentials("a") || m.providers["a"] != nil {
		t.Error("expected a's credentials and provider gone")
	}
	if m.primaryAccountID != "b" {
		t.Errorf("expected b to become primary, got %q", m.primaryAccountID)
	}
}

func TestDisconnect_LastAccountReturnsToTheLoginScreen(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	savedAccount(t, repository, authenticator, domain.Account{Auth: domain.AuthMethodOAuth, ID: "only", Name: "only", Provider: domain.ProviderGitHub})
	m := startModel(t, repository, authenticator)

	m, _ = handleLogoutCommand(m, nil)
	m = pressAndPump(t, m, keyConfirm)

	if m.state != ViewLogin || !m.loginView.IsWelcome() || len(m.providers) != 0 {
		t.Errorf("expected the welcome login screen, got state %v", m.state)
	}
}

func TestToggleAccount_DeactivatesWithoutDisconnecting(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	savedAccount(t, repository, authenticator, domain.Account{Auth: domain.AuthMethodOAuth, ID: "a", Name: "a", Provider: domain.ProviderGitHub})
	savedAccount(t, repository, authenticator, domain.Account{Auth: domain.AuthMethodOAuth, ID: "b", Name: "b", Provider: domain.ProviderAzureDevOps})
	m := startModel(t, repository, authenticator)
	m = m.openAccounts()

	m = pressAndPump(t, m, keySpace)

	if m.providers["a"] != nil || m.providers["b"] == nil {
		t.Errorf("expected only b active, got %v", m.providers)
	}
	if m.connections["a"] == nil {
		t.Error("expected a to stay connected while inactive")
	}

	m = pressAndPump(t, m, keySpace)
	if m.providers["a"] == nil {
		t.Error("expected a active again without signing in")
	}
}

func TestAddAccount_FromTheAccountsViewCancelReturnsThere(t *testing.T) {
	repository := &mockRepository{}
	authenticator := signintest.NewAuthenticator()
	savedAccount(t, repository, authenticator, domain.Account{Auth: domain.AuthMethodOAuth, ID: "a", Name: "a", Provider: domain.ProviderGitHub})
	m := startModel(t, repository, authenticator)
	m = m.openAccounts()

	m = pressAndPump(t, m, pat.KeyAdd)
	if m.state != ViewLogin || m.loginView.IsWelcome() {
		t.Fatalf("expected the add-account menu, got state %v", m.state)
	}
	m = pressAndPump(t, m, keyEsc)

	if m.state != ViewAccounts {
		t.Errorf("expected to return to the accounts view, got %v", m.state)
	}
}

func TestLoginCommand_RejectsUnknownProviders(t *testing.T) {
	m := startModel(t, &mockRepository{}, signintest.NewAuthenticator())

	m, cmd := handleLoginCommand(m, []string{"gitlab"})

	if cmd != nil || !strings.Contains(m.statusBar.Message(), "Unknown provider") {
		t.Error("expected an error for an unknown provider")
	}
}
