package ui

import (
	"context"
	"errors"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/google/uuid"
	"github.com/jaforsgren/LGTMFaster/internal/auth"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/logger"
	"github.com/jaforsgren/LGTMFaster/internal/pat"
	"github.com/jaforsgren/LGTMFaster/internal/signin"
	"github.com/jaforsgren/LGTMFaster/internal/ui/components"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
	"github.com/jaforsgren/LGTMFaster/internal/ui/views"
)

const (
	noOrganizationChosenMessage = "Choose at least one organization"
	organizationsFailedFormat   = "Could not list your organizations: %v"
	signedInFormat              = "Signed in to %s as %s"
	unknownProviderFormat       = "Unknown provider %q: use github or azure"
)

// loginAttempt is the sign-in in progress. Its generation tells its messages apart from those of
// an attempt that was cancelled or replaced.
type loginAttempt struct {
	generation int
	provider   domain.ProviderType
	accountID  string
	tenantID   string
	// existing is the account being signed in again, nil for a new one.
	existing *domain.Account
	ctx      context.Context
	cancel   context.CancelFunc
	identity auth.Identity
}

type LoginStartedMsg struct {
	generation int
	login      auth.Login
	err        error
}

type LoginCompletedMsg struct {
	generation int
	accountID  string
	identity   auth.Identity
	err        error
}

type OrganizationsLoadedMsg struct {
	generation    int
	organizations []string
	err           error
}

// openLogin shows the provider menu. welcome is the first-run screen, which quits rather than
// going back.
func (m Model) openLogin(welcome bool, notice string) (Model, tea.Cmd) {
	m = m.enterLoginView()
	m.cancelLogin()
	m.login = nil
	m.loginView.ShowProviders(welcome, len(m.accounts) > 0, notice)
	return m, nil
}

func (m Model) enterLoginView() Model {
	if m.state != ViewLogin {
		m.loginOrigin = m.state
	}
	m.state = ViewLogin
	m.topBar.SetView(components.ViewNameLogin)
	m.updateShortcuts()
	return m
}

// startLogin asks the provider for a device code. existing signs that account in again.
func (m Model) startLogin(provider domain.ProviderType, existing *domain.Account, tenantID string) (Model, tea.Cmd) {
	m = m.enterLoginView()
	m.cancelLogin()

	accountID := uuid.New().String()
	if existing != nil {
		accountID = existing.ID
	}
	ctx, cancel := context.WithCancel(m.ctx)
	m.loginGeneration++
	attempt := &loginAttempt{
		generation: m.loginGeneration,
		provider:   provider,
		accountID:  accountID,
		tenantID:   tenantID,
		existing:   existing,
		ctx:        ctx,
		cancel:     cancel,
	}
	m.login = attempt
	m.loginView.ShowStarting(provider)
	logger.Log("UI: Starting %s sign-in", provider)

	authenticator := m.authenticator
	return m, func() tea.Msg {
		login, err := authenticator.StartLogin(ctx, provider, accountID, auth.LoginOptions{TenantID: tenantID})
		return LoginStartedMsg{generation: attempt.generation, login: login, err: err}
	}
}

func (m Model) handleLoginStarted(msg LoginStartedMsg) (tea.Model, tea.Cmd) {
	attempt := m.currentLogin(msg.generation)
	if attempt == nil {
		return m, nil
	}
	if msg.err != nil {
		return m.failLogin(msg.err), nil
	}

	code := msg.login.DeviceCode()
	m.loginView.ShowDeviceCode(attempt.provider, code.VerificationURL, code.UserCode)
	login := msg.login
	return m, func() tea.Msg {
		identity, err := login.Wait(attempt.ctx)
		return LoginCompletedMsg{generation: attempt.generation, accountID: attempt.accountID, identity: identity, err: err}
	}
}

func (m Model) handleLoginCompleted(msg LoginCompletedMsg) (tea.Model, tea.Cmd) {
	attempt := m.currentLogin(msg.generation)
	if attempt == nil {
		m.discardAbandonedCredentials(msg)
		return m, nil
	}
	if msg.err != nil {
		return m.failLogin(msg.err), nil
	}

	logger.Log("UI: Signed in to %s as %s", attempt.provider, msg.identity.Username)
	attempt.identity = msg.identity

	switch {
	case attempt.existing != nil:
		return m.finishReauthentication(attempt)
	case attempt.provider == domain.ProviderAzureDevOps:
		m.loginView.ShowOrganizationsLoading()
		return m, m.loadOrganizations(attempt)
	}
	accounts, err := signin.NewAccounts(m.authenticator, m.accounts, attempt.provider, attempt.accountID, msg.identity, nil)
	if err != nil {
		return m.failLogin(err), nil
	}
	return m.saveNewAccounts(accounts)
}

// discardAbandonedCredentials removes what a cancelled sign-in stored if it completed anyway.
func (m Model) discardAbandonedCredentials(msg LoginCompletedMsg) {
	if msg.err != nil || m.findAccount(msg.accountID) != nil {
		return
	}
	if err := m.authenticator.RemoveCredentials(msg.accountID); err != nil {
		logger.LogError("DISCARD_LOGIN", msg.accountID, err)
	}
}

func (m Model) loadOrganizations(attempt *loginAttempt) tea.Cmd {
	authenticator, factory := m.authenticator, m.providerFactory
	account := domain.Account{ID: attempt.accountID, Provider: attempt.provider, TenantID: attempt.identity.TenantID}
	return func() tea.Msg {
		session, err := authenticator.Connect(attempt.ctx, account)
		if err != nil {
			return OrganizationsLoadedMsg{generation: attempt.generation, err: err}
		}
		organizations, err := factory.ListOrganizations(attempt.ctx, session.HTTPClient())
		return OrganizationsLoadedMsg{generation: attempt.generation, organizations: organizations, err: err}
	}
}

func (m Model) handleOrganizationsLoaded(msg OrganizationsLoadedMsg) (tea.Model, tea.Cmd) {
	if m.currentLogin(msg.generation) == nil {
		return m, nil
	}
	if msg.err != nil {
		logger.LogError("LIST_ORGANIZATIONS", "Azure DevOps", msg.err)
		m.statusBar.SetMessage(fmt.Sprintf(organizationsFailedFormat, msg.err), true)
	}
	m.loginView.ShowOrganizations(msg.organizations)
	return m, nil
}

// confirmOrganizations creates an account per chosen organization.
func (m Model) confirmOrganizations() (Model, tea.Cmd) {
	attempt := m.login
	if attempt == nil || attempt.existing != nil {
		return m, nil
	}
	accounts, err := signin.NewAccounts(m.authenticator, m.accounts, attempt.provider, attempt.accountID, attempt.identity, m.loginView.ChosenOrganizations())
	if errors.Is(err, signin.ErrNoOrganization) {
		m.statusBar.SetMessage(noOrganizationChosenMessage, true)
		return m, nil
	}
	if err != nil {
		return m.failLogin(err), nil
	}
	return m.saveNewAccounts(accounts)
}

// saveNewAccounts stores the signed-in accounts and opens the pull requests once they connect. An
// account that is already configured takes over the new credentials instead of being duplicated.
func (m Model) saveNewAccounts(accounts []domain.Account) (Model, tea.Cmd) {
	attempt := m.login
	takenOver, err := signin.SaveAccounts(m.repository, m.authenticator, m.accounts, accounts)
	for _, accountID := range takenOver {
		m = m.forgetConnection(accountID)
	}
	if err != nil {
		return m.failLogin(err), nil
	}

	m.login = nil
	m.openPRsWhenReady = true
	m.loginView.ShowConnecting(attempt.provider)
	m.statusBar.SetMessage(fmt.Sprintf(signedInFormat, attempt.provider.DisplayName(), attempt.identity.Username), false)
	return m, m.loadAccounts()
}

// finishReauthentication keeps the account, updating who it is signed in as, and reconnects it.
func (m Model) finishReauthentication(attempt *loginAttempt) (Model, tea.Cmd) {
	account := *attempt.existing
	account.Username = attempt.identity.Username
	if attempt.identity.TenantID != "" {
		account.TenantID = attempt.identity.TenantID
	}
	if err := m.repository.SaveAccount(account); err != nil {
		return m.failLogin(err), nil
	}

	m.login = nil
	m = m.forgetConnection(account.ID)
	m.statusBar.SetMessage(fmt.Sprintf(signedInFormat, account.Provider.DisplayName(), account.Username), false)
	m = m.returnFromLogin()
	return m, m.loadAccounts()
}

// openPATForm opens the PAT form for a new account of the provider, or to edit existing.
func (m Model) openPATForm(provider domain.ProviderType, existing *domain.Account) Model {
	m = m.enterLoginView()
	m.cancelLogin()
	m.login = nil
	m.loginView.ShowPATForm(provider, existing)
	return m
}

// savePATAccount stores the PAT form's account in pats.yaml. A new one opens the pull requests once
// it connects, like a new sign-in; an edited one reconnects with its new token.
func (m Model) savePATAccount() (Model, tea.Cmd) {
	account, err := m.loginView.PATAccount()
	if err != nil {
		m.loginView.ShowPATError(err.Error())
		return m, nil
	}
	editing := m.loginView.IsEditingExistingPAT()
	if !editing {
		account.ID = uuid.New().String()
	}
	if err := m.repository.SaveAccount(account); err != nil {
		logger.LogError("SAVE_PAT", account.Name, err)
		m.loginView.ShowPATError(err.Error())
		return m, nil
	}

	m = m.forgetConnection(account.ID)
	if editing {
		m.statusBar.SetMessage(pat.UpdatedMessage(account.Name), false)
		return m.returnFromLogin(), m.loadAccounts()
	}
	m.openPRsWhenReady = true
	m.loginView.ShowConnecting(account.Provider)
	m.statusBar.SetMessage(pat.AddedMessage(account.Name), false)
	return m, m.loadAccounts()
}

func (m Model) failLogin(err error) Model {
	logger.LogError("LOGIN", string(m.loginView.Provider()), err)
	m.loginView.ShowError(m.loginView.Provider(), loginErrorMessage(err))
	return m
}

func loginErrorMessage(err error) string {
	switch {
	case errors.Is(err, auth.ErrLoginDenied):
		return "Authorization was denied in the browser."
	case errors.Is(err, auth.ErrLoginExpired):
		return "The code expired before it was authorized."
	}
	return "Sign-in failed: " + err.Error()
}

// handleLoginEnter acts on the focused menu entry, button or organization.
func (m Model) handleLoginEnter() (Model, tea.Cmd) {
	switch m.loginView.Step() {
	case views.LoginStepChooseProvider:
		switch m.loginView.SelectedChoice() {
		case views.LoginChoiceGitHub:
			m.loginView.ShowMethods(domain.ProviderGitHub)
			return m, nil
		case views.LoginChoiceAzureDevOps:
			m.loginView.ShowMethods(domain.ProviderAzureDevOps)
			return m, nil
		case views.LoginChoiceManageAccounts:
			return m.openAccounts(), nil
		}
		return m.leaveLogin()
	case views.LoginStepChooseMethod:
		switch m.loginView.SelectedMethod() {
		case views.LoginMethodBrowser:
			return m.startLogin(m.loginView.Provider(), nil, "")
		case views.LoginMethodPAT:
			return m.openPATForm(m.loginView.Provider(), nil), nil
		}
		m.loginView.ShowProviders(m.loginView.IsWelcome(), len(m.accounts) > 0, "")
		return m, nil
	case views.LoginStepPATForm:
		return m.savePATAccount()
	case views.LoginStepAuthorizing:
		if m.loginView.SelectedButton() == views.LoginButtonOpenBrowser {
			return m.openLoginBrowser()
		}
		return m.cancelLoginStep()
	case views.LoginStepChooseOrganizations:
		return m.confirmOrganizations()
	case views.LoginStepFailed:
		return m.retryLogin()
	}
	return m, nil
}

func (m Model) retryLogin() (Model, tea.Cmd) {
	if m.login == nil {
		return m.startLogin(m.loginView.Provider(), nil, "")
	}
	return m.startLogin(m.login.provider, m.login.existing, m.login.tenantID)
}

func (m Model) openLoginBrowser() (Model, tea.Cmd) {
	url := m.loginView.VerificationURL()
	if m.loginView.Step() != views.LoginStepAuthorizing || url == "" {
		return m, nil
	}
	if err := kit.OpenURL(url); err != nil {
		m.statusBar.SetMessage(fmt.Sprintf("Failed to open the browser: %v", err), true)
	}
	return m, nil
}

// cancelLoginStep backs out of the current step: a sign-in in progress returns to the provider
// menu (or to where a sign-in again started), the menu itself leaves the login screen.
func (m Model) cancelLoginStep() (Model, tea.Cmd) {
	if m.loginView.Step() == views.LoginStepChooseProvider {
		if m.loginView.IsWelcome() {
			return m, nil
		}
		return m.leaveLogin()
	}
	if m.loginView.Step() == views.LoginStepConnecting {
		return m, nil
	}
	if m.loginView.Step() == views.LoginStepChooseMethod {
		m.loginView.ShowProviders(m.loginView.IsWelcome(), len(m.accounts) > 0, "")
		return m, nil
	}
	if m.loginView.Step() == views.LoginStepPATForm {
		if m.loginView.IsEditingExistingPAT() {
			return m.returnFromLogin(), nil
		}
		m.loginView.ShowMethods(m.loginView.Provider())
		return m, nil
	}

	attempt := m.login
	m.cancelLogin()
	m.login = nil
	if attempt != nil && attempt.existing == nil && m.loginView.Step() == views.LoginStepChooseOrganizations {
		if err := m.authenticator.RemoveCredentials(attempt.accountID); err != nil {
			logger.LogError("DISCARD_LOGIN", attempt.accountID, err)
		}
	}
	if attempt != nil && attempt.existing != nil {
		return m.returnFromLogin(), nil
	}
	m.loginView.ShowProviders(m.loginView.IsWelcome(), len(m.accounts) > 0, "")
	return m, nil
}

// leaveLogin quits from the welcome screen and returns to the previous view otherwise.
func (m Model) leaveLogin() (Model, tea.Cmd) {
	m.cancelLogin()
	m.login = nil
	if m.loginView.IsWelcome() && len(m.providers) == 0 {
		return m.quit()
	}
	return m.returnFromLogin(), nil
}

func (m Model) returnFromLogin() Model {
	switch m.loginOrigin {
	case ViewDashboard:
		if len(m.providers) > 0 {
			model, _ := m.openDashboard()
			return model
		}
	case ViewPRList:
		if len(m.providers) > 0 {
			return m.showPRList()
		}
	}
	return m.openAccounts()
}

func (m Model) cancelLogin() {
	if m.login != nil {
		m.login.cancel()
	}
}

func (m Model) currentLogin(generation int) *loginAttempt {
	if m.login == nil || m.login.generation != generation {
		return nil
	}
	return m.login
}

// handleLoginCommand opens the login menu, or with a provider ("github", "azure") and an optional
// Microsoft Entra tenant starts that sign-in straight away.
func handleLoginCommand(m Model, args []string) (Model, tea.Cmd) {
	if len(args) == 0 {
		return m.openLogin(len(m.accounts) == 0, "")
	}
	provider, err := signin.ParseProvider(args[0])
	if err != nil {
		m.statusBar.SetMessage(fmt.Sprintf(unknownProviderFormat, args[0]), true)
		return m, nil
	}
	tenantID := ""
	if len(args) > 1 {
		tenantID = args[1]
	}
	return m.startLogin(provider, nil, tenantID)
}

func handleAccountsCommand(m Model, args []string) (Model, tea.Cmd) {
	return m.openAccounts(), m.loadAccounts()
}

// handleLogoutCommand asks to disconnect the account under the cursor in the accounts view, or the
// primary account from anywhere else.
func handleLogoutCommand(m Model, args []string) (Model, tea.Cmd) {
	if m.state != ViewAccounts {
		m = m.openAccounts()
		m.accountsView.SelectAccount(m.primaryAccountID)
	}
	return m.handleBeginDisconnect()
}
