package ui

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jaforsgren/LGTMFaster/internal/auth"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/logger"
	"github.com/jaforsgren/LGTMFaster/internal/ui/components"
	"github.com/jaforsgren/LGTMFaster/internal/ui/views"
)

// accountConnectTimeout bounds restoring one account's session and building its provider.
const accountConnectTimeout = 30 * time.Second

const (
	noActiveAccountMessage   = "No active account is connected. Open :accounts to add one."
	signInAgainNotice        = "None of your accounts could connect. Choose Manage accounts: press r to sign in again or e to fix a PAT."
	accountsSignInMessage    = "%d account(s) need to sign in again: open :accounts and press r"
	accountsConnectingFormat = "Connecting %d account(s)..."
	primaryAccountFormat     = "%s is the primary account"
	revealOnlyPATMessage     = "Only a PAT account has a token to show"
	editOnlyPATMessage       = "Only a PAT account can be edited; press r to sign an OAuth account in again"
)

var errNoActiveAccount = errors.New("no active account is connected")

// accountConnection is a connected account's credentials, PAT or OAuth session, and the provider
// built on them.
type accountConnection struct {
	credentials auth.Credentials
	provider    domain.Provider
}

type AccountsLoadedMsg struct {
	accounts []domain.Account
}

type AccountConnectedMsg struct {
	account     domain.Account
	credentials auth.Credentials
	provider    domain.Provider
	err         error
}

func (m Model) loadAccounts() tea.Cmd {
	return func() tea.Msg {
		accounts, err := m.repository.ListAccounts()
		if err != nil {
			return ErrorMsg{err: err}
		}
		return AccountsLoadedMsg{accounts: accounts}
	}
}

// handleAccountsLoaded connects the active accounts that are not connected yet. Each connects on
// its own, so one that fails does not hold up the others; accountsReady runs once all are done.
func (m Model) handleAccountsLoaded(msg AccountsLoadedMsg) (tea.Model, tea.Cmd) {
	m.accounts = msg.accounts
	m = m.forgetRemovedAccounts()

	if len(m.accounts) == 0 {
		m = m.refreshAccounts()
		return m.openLogin(true, "")
	}

	var connects []tea.Cmd
	statuses := maps.Clone(m.accountStatuses)
	for _, account := range m.accounts {
		if !account.IsSelected || !m.needsConnecting(account.ID) {
			continue
		}
		statuses[account.ID] = domain.AccountStatusConnecting
		connects = append(connects, m.connectAccount(account))
	}
	m.accountStatuses = statuses
	m.pendingConnections += len(connects)
	m = m.refreshAccounts()

	if m.pendingConnections == 0 {
		return m.accountsReady()
	}
	m.statusBar.SetMessage(fmt.Sprintf(accountsConnectingFormat, m.pendingConnections), false)
	return m, tea.Batch(connects...)
}

// connectAccount restores the account's credentials, from its token for a PAT or its stored
// session for OAuth, and builds its provider.
func (m Model) connectAccount(account domain.Account) tea.Cmd {
	authenticator, factory, parent := m.authenticator, m.providerFactory, m.ctx
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(parent, accountConnectTimeout)
		defer cancel()

		credentials, err := authenticator.Credentials(ctx, account)
		if err != nil {
			return AccountConnectedMsg{account: account, err: err}
		}
		provider, err := factory.NewProvider(ctx, account, credentials)
		return AccountConnectedMsg{account: account, credentials: credentials, provider: provider, err: err}
	}
}

func (m Model) handleAccountConnected(msg AccountConnectedMsg) (tea.Model, tea.Cmd) {
	m.pendingConnections = max(0, m.pendingConnections-1)
	if m.findAccount(msg.account.ID) == nil {
		return m, nil
	}

	statuses := maps.Clone(m.accountStatuses)
	if msg.err != nil {
		logger.LogError("CONNECT_ACCOUNT", msg.account.Name, msg.err)
		statuses[msg.account.ID] = domain.AccountStatusUnavailable
		if auth.IsSignInRequired(msg.err) {
			statuses[msg.account.ID] = domain.AccountStatusNeedsSignIn
		}
	} else {
		connections := maps.Clone(m.connections)
		connections[msg.account.ID] = &accountConnection{credentials: msg.credentials, provider: msg.provider}
		m.connections = connections
		statuses[msg.account.ID] = domain.AccountStatusConnected
	}
	m.accountStatuses = statuses
	m = m.refreshAccounts()

	if m.pendingConnections > 0 {
		return m, nil
	}
	return m.accountsReady()
}

// accountsReady runs once every active account has connected or failed to. Without any connected
// account the login screen opens; on startup and after a new sign-in the pull requests load.
func (m Model) accountsReady() (Model, tea.Cmd) {
	if len(m.providers) == 0 {
		if !m.isInitialStartup && (m.state == ViewAccounts || m.state == ViewLogin) {
			m.statusBar.SetMessage(noActiveAccountMessage, true)
			return m, nil
		}
		return m.openLogin(true, signInAgainNotice)
	}

	if needSignIn := m.countAccountsNeedingSignIn(); needSignIn > 0 {
		m.statusBar.SetMessage(fmt.Sprintf(accountsSignInMessage, needSignIn), true)
	} else {
		m.statusBar.ClearMessage()
	}

	if m.isInitialStartup || m.openPRsWhenReady {
		m.isInitialStartup = false
		m.openPRsWhenReady = false
		m.prCache = nil
		m.loadingState = LoadingState{}
		m.state = ViewDashboard
		m.topBar.SetView(components.ViewNameDashboard)
		m.updateShortcuts()
		logger.Log("UI: Opening the dashboard with %d active account(s)", len(m.providers))
		runs := m.watchDashboardRuns()
		var newPR tea.Cmd
		m, newPR = m.openStartupPR()
		return m, tea.Batch(m.loadPRsStreaming(), runs, newPR)
	}

	if m.prCache != nil {
		return m, m.loadPRsInBackground()
	}
	return m, nil
}

// syncSessionStatuses marks the accounts whose provider rejected their credentials since the last
// message, so the accounts view and top bar ask them to sign in again.
func (m Model) syncSessionStatuses() Model {
	var rejected []string
	for id, connection := range m.connections {
		if connection.credentials != nil && connection.credentials.SignInRequired() && m.accountStatuses[id] != domain.AccountStatusNeedsSignIn {
			rejected = append(rejected, id)
		}
	}
	if len(rejected) == 0 {
		return m
	}

	statuses := maps.Clone(m.accountStatuses)
	for _, id := range rejected {
		statuses[id] = domain.AccountStatusNeedsSignIn
	}
	m.accountStatuses = statuses
	m.statusBar.SetMessage(fmt.Sprintf(accountsSignInMessage, m.countAccountsNeedingSignIn()), true)
	return m.refreshAccounts()
}

// refreshAccounts rebuilds the active providers, finds the primary account, and redraws the account lists.
func (m Model) refreshAccounts() Model {
	providers := make(map[string]domain.Provider)
	m.primaryAccountID = ""
	selected := 0
	for _, account := range m.accounts {
		if !account.IsSelected {
			continue
		}
		selected++
		if account.IsPrimary {
			m.primaryAccountID = account.ID
		}
		connection := m.connections[account.ID]
		if connection == nil || m.accountStatuses[account.ID] == domain.AccountStatusNeedsSignIn {
			continue
		}
		providers[account.ID] = connection.provider
	}
	m.providers = providers

	m.accountsView.SetAccounts(m.accounts, m.accountStatuses)
	m.topBar.SetAccountCounts(selected, len(m.accounts))
	m.topBar.SetAccounts(topBarAccounts(m.accounts, m.accountStatuses))
	return m
}

// forgetRemovedAccounts drops the sessions and statuses of accounts no longer configured.
func (m Model) forgetRemovedAccounts() Model {
	connections := make(map[string]*accountConnection)
	statuses := make(map[string]domain.AccountStatus)
	for _, account := range m.accounts {
		if connection, ok := m.connections[account.ID]; ok {
			connections[account.ID] = connection
		}
		if status, ok := m.accountStatuses[account.ID]; ok {
			statuses[account.ID] = status
		}
	}
	m.connections = connections
	m.accountStatuses = statuses
	return m
}

// forgetConnection makes the account connect again on the next accounts load.
func (m Model) forgetConnection(accountID string) Model {
	connections := maps.Clone(m.connections)
	delete(connections, accountID)
	statuses := maps.Clone(m.accountStatuses)
	delete(statuses, accountID)
	m.connections = connections
	m.accountStatuses = statuses
	return m
}

// needsConnecting skips accounts already connected or connecting, and accounts that can only
// recover by signing in again.
func (m Model) needsConnecting(accountID string) bool {
	if m.connections[accountID] != nil {
		return false
	}
	status := m.accountStatuses[accountID]
	return status != domain.AccountStatusConnecting && status != domain.AccountStatusNeedsSignIn
}

func (m Model) countAccountsNeedingSignIn() int {
	count := 0
	for _, account := range m.accounts {
		if account.IsSelected && m.accountStatuses[account.ID] == domain.AccountStatusNeedsSignIn {
			count++
		}
	}
	return count
}

func (m Model) findAccount(id string) *domain.Account {
	for _, account := range m.accounts {
		if account.ID == id {
			return &account
		}
	}
	return nil
}

func (m Model) openAccounts() Model {
	m.state = ViewAccounts
	m.topBar.SetView(components.ViewNameAccounts)
	m.topBar.SetContext("", "")
	m.topBar.SetStats(0, 0)
	m.topBar.SetPRBreakdown(0, 0, 0)
	m.updateShortcuts()
	return m
}

// handleAccountToggle activates or deactivates the account under the cursor.
func (m Model) handleAccountToggle() (Model, tea.Cmd) {
	account := m.accountsView.SelectedAccount()
	if account == nil {
		return m, nil
	}
	if err := m.repository.ToggleAccountSelection(account.ID); err != nil {
		m.statusBar.SetMessage(err.Error(), true)
		return m, nil
	}
	return m, m.loadAccounts()
}

// handleAccountsContinue loads the pull requests of the active accounts.
func (m Model) handleAccountsContinue() (Model, tea.Cmd) {
	if len(m.providers) == 0 {
		m.statusBar.SetMessage(noActiveAccountMessage, true)
		return m, nil
	}
	return m, m.loadPRsWithCache()
}

func (m Model) handleBeginDisconnect() (Model, tea.Cmd) {
	if !m.accountsView.BeginDisconnect() {
		m.statusBar.SetMessage("No account selected", true)
	}
	return m, nil
}

// confirmDisconnect removes the account: an OAuth account's credentials from the credential store,
// a PAT account's token from pats.yaml. Its pull requests are reloaded without it, and the login
// screen opens when it was the last account.
func (m Model) confirmDisconnect() (Model, tea.Cmd) {
	account := m.accountsView.TakeDisconnect()
	if account == nil {
		return m, nil
	}
	if account.IsOAuth() {
		if err := m.authenticator.RemoveCredentials(account.ID); err != nil {
			m.statusBar.SetMessage(fmt.Sprintf("Failed to remove the credentials of %s: %v", account.Name, err), true)
			return m, nil
		}
	}
	if err := m.repository.DeleteAccount(account.ID); err != nil {
		m.statusBar.SetMessage(fmt.Sprintf("Failed to disconnect %s: %v", account.Name, err), true)
		return m, nil
	}
	m = m.forgetConnection(account.ID)
	m.statusBar.SetMessage(fmt.Sprintf("Disconnected %s", account.Name), false)
	return m, m.loadAccounts()
}

// handleReauthenticate signs the OAuth account under the cursor in again, keeping its ID and
// settings; for a PAT account it opens the form to replace the token.
func (m Model) handleReauthenticate() (Model, tea.Cmd) {
	account := m.accountsView.SelectedAccount()
	if account == nil {
		return m, nil
	}
	if !account.IsOAuth() {
		return m.openPATForm(account.Provider, account), nil
	}
	return m.startLogin(account.Provider, account, account.TenantID)
}

// handleEditAccount opens the form to edit the PAT account under the cursor.
func (m Model) handleEditAccount() (Model, tea.Cmd) {
	account := m.accountsView.SelectedAccount()
	if account == nil {
		return m, nil
	}
	if account.IsOAuth() {
		m.statusBar.SetMessage(editOnlyPATMessage, true)
		return m, nil
	}
	return m.openPATForm(account.Provider, account), nil
}

// handleRevealToken shows or hides the token of the PAT account under the cursor.
func (m Model) handleRevealToken() (Model, tea.Cmd) {
	if !m.accountsView.ToggleReveal() {
		m.statusBar.SetMessage(revealOnlyPATMessage, true)
	}
	return m, nil
}

// handleSetPrimaryAccount makes the account under the cursor the primary one, the account the
// command line opens pull requests with first.
func (m Model) handleSetPrimaryAccount() (Model, tea.Cmd) {
	account := m.accountsView.SelectedAccount()
	if account == nil {
		return m, nil
	}
	if err := m.repository.SetPrimaryAccount(account.ID); err != nil {
		m.statusBar.SetMessage(err.Error(), true)
		return m, nil
	}
	m.statusBar.SetMessage(fmt.Sprintf(primaryAccountFormat, account.Name), false)
	return m, m.loadAccounts()
}

func topBarAccounts(accounts []domain.Account, statuses map[string]domain.AccountStatus) []components.Account {
	shown := make([]components.Account, len(accounts))
	for i, account := range accounts {
		shown[i] = components.Account{
			Name:     account.Name,
			Provider: account.Provider.DisplayName() + " " + account.Auth.DisplayName(),
			Selected: account.IsSelected,
			Primary:  account.IsPrimary,
			Status:   views.AccountStatusLabel(statuses[account.ID]),
			Healthy:  statuses[account.ID] != domain.AccountStatusNeedsSignIn && statuses[account.ID] != domain.AccountStatusUnavailable,
		}
	}
	return shown
}
