package views

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/pat"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
	"github.com/jaforsgren/LGTMFaster/internal/ui/theme"
)

const (
	accountsTitle              = "Accounts"
	accountProviderColumnWidth = 14
	accountAuthColumnWidth     = 26
	accountStatusColumnWidth   = 18
	accountNameColumnMinWidth  = 16
	accountIdentityColumnWidth = 32
	accountActiveIcon          = "●"
	accountInactiveIcon        = "○"
	accountPrimarySuffix       = " (primary)"
	accountIdentitySeparator   = " / "
	accountsConfirmRows        = 2
	accountsEmptyMessage       = "No accounts yet. Press a to sign in or add a personal access token."
	disconnectOAuthPromptText  = "Disconnect %s? Its credentials are removed from this computer. (y/n)"
	deletePATPromptText        = "Delete %s? Its token is removed from pats.yaml. (y/n)"
)

var (
	accountConfirmStyle = lipgloss.NewStyle().Foreground(theme.ColorLabel).Bold(true)
	accountProblemStyle = lipgloss.NewStyle().Foreground(theme.ColorAlert)
	// accountRowStyles colour a whole row by its status; cells cannot carry their own colour
	// because the list pads them by their plain width.
	accountRowStyles = map[domain.AccountStatus]lipgloss.Style{
		domain.AccountStatusConnected:   listRowStyle,
		domain.AccountStatusConnecting:  listRowStyle,
		domain.AccountStatusNeedsSignIn: accountProblemStyle,
		domain.AccountStatusUnavailable: accountProblemStyle,
		domain.AccountStatusInactive:    listMutedStyle,
	}
	accountStatusLabels = map[domain.AccountStatus]string{
		domain.AccountStatusConnected:   "Connected",
		domain.AccountStatusConnecting:  "Connecting...",
		domain.AccountStatusNeedsSignIn: "Sign-in required",
		domain.AccountStatusUnavailable: "Unavailable",
		domain.AccountStatusInactive:    "Inactive",
	}
)

// AccountStatusLabel is how a status reads in the accounts list and the top bar.
func AccountStatusLabel(status domain.AccountStatus) string {
	if label, ok := accountStatusLabels[status]; ok {
		return label
	}
	return accountStatusLabels[domain.AccountStatusInactive]
}

// AccountsViewModel lists the accounts of both kinds, OAuth sign-ins and personal access tokens:
// ● marks the active ones, whose pull requests and pipelines are loaded, and each row shows how
// far its connection got this session. A PAT's token is masked unless revealed.
type AccountsViewModel struct {
	accounts   []domain.Account
	statuses   map[string]domain.AccountStatus
	cursor     kit.ListCursor
	confirming *domain.Account
	revealedID string
	width      int
	height     int
}

func NewAccountsView() *AccountsViewModel {
	return &AccountsViewModel{cursor: kit.NewListCursor(), statuses: map[string]domain.AccountStatus{}}
}

func (m *AccountsViewModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.cursor.SetVisibleRows(height - listChromeRows - accountsConfirmRows)
}

// SetAccounts keeps the cursor on the same account when it is still listed.
func (m *AccountsViewModel) SetAccounts(accounts []domain.Account, statuses map[string]domain.AccountStatus) {
	selectedID := ""
	if selected := m.SelectedAccount(); selected != nil {
		selectedID = selected.ID
	}
	m.accounts = accounts
	m.statuses = statuses
	m.cursor.Reset()
	if selectedID != "" {
		m.SelectAccount(selectedID)
	}
	if m.confirming != nil && m.indexOf(m.confirming.ID) < 0 {
		m.confirming = nil
	}
}

func (m *AccountsViewModel) MoveUp() {
	m.cursor.MoveUp()
	m.revealedID = ""
}

func (m *AccountsViewModel) MoveDown() {
	m.cursor.MoveDown(len(m.accounts))
	m.revealedID = ""
}

func (m *AccountsViewModel) SelectedAccount() *domain.Account {
	index := m.cursor.Index()
	if index < 0 || index >= len(m.accounts) {
		return nil
	}
	account := m.accounts[index]
	return &account
}

// SelectAccount moves the cursor to the account, if it is listed.
func (m *AccountsViewModel) SelectAccount(id string) {
	if index := m.indexOf(id); index >= 0 {
		m.cursor.SetIndex(index, len(m.accounts))
	}
}

// ToggleReveal shows or hides the selected PAT account's token; false when it is not a PAT.
func (m *AccountsViewModel) ToggleReveal() bool {
	selected := m.SelectedAccount()
	if selected == nil || selected.IsOAuth() {
		return false
	}
	if m.revealedID == selected.ID {
		m.revealedID = ""
	} else {
		m.revealedID = selected.ID
	}
	return true
}

// BeginDisconnect asks to confirm disconnecting the selected account; false when there is none.
func (m *AccountsViewModel) BeginDisconnect() bool {
	m.confirming = m.SelectedAccount()
	return m.confirming != nil
}

func (m *AccountsViewModel) IsConfirmingDisconnect() bool {
	return m.confirming != nil
}

// TakeDisconnect returns the account whose disconnect was confirmed and ends the confirmation.
func (m *AccountsViewModel) TakeDisconnect() *domain.Account {
	account := m.confirming
	m.confirming = nil
	return account
}

func (m *AccountsViewModel) CancelDisconnect() {
	m.confirming = nil
}

func (m *AccountsViewModel) View() string {
	var b strings.Builder
	b.WriteString(listStyles.RenderTitle(accountsTitle))
	b.WriteString("\n\n")

	if len(m.accounts) == 0 {
		b.WriteString(listMutedStyle.Render(accountsEmptyMessage))
		return b.String()
	}

	b.WriteString(listStyles.RenderRows(m.columns(), len(m.accounts), m.cursor, m.row))

	if m.confirming != nil {
		b.WriteString("\n")
		b.WriteString(accountConfirmStyle.Render(fmt.Sprintf(confirmPrompt(*m.confirming), m.confirming.Name)))
	}
	return b.String()
}

func confirmPrompt(account domain.Account) string {
	if account.IsOAuth() {
		return disconnectOAuthPromptText
	}
	return deletePATPromptText
}

func (m *AccountsViewModel) columns() []kit.ListColumn {
	fixed := accountProviderColumnWidth + accountAuthColumnWidth + accountIdentityColumnWidth + accountStatusColumnWidth
	return []kit.ListColumn{
		{Title: "ACCOUNT", Width: kit.FlexColumnWidth(m.width, fixed, accountNameColumnMinWidth)},
		{Title: "PROVIDER", Width: accountProviderColumnWidth},
		{Title: "AUTH", Width: accountAuthColumnWidth},
		{Title: "SIGNED IN AS", Width: accountIdentityColumnWidth},
		{Title: "STATUS", Width: accountStatusColumnWidth},
	}
}

func (m *AccountsViewModel) row(index int) kit.ListRow {
	account := m.accounts[index]
	icon := kit.RenderListIcon(accountInactiveIcon, theme.ColorFaint)
	if account.IsSelected {
		icon = kit.RenderListIcon(accountActiveIcon, theme.ColorOK)
	}

	name := account.Name
	if account.IsPrimary {
		name += accountPrimarySuffix
	}
	identities := slices.DeleteFunc([]string{account.Organization, account.Username}, func(part string) bool { return part == "" })

	status := m.statuses[account.ID]
	if status == "" {
		status = domain.AccountStatusInactive
	}
	return kit.ListRow{
		Icon:   icon,
		Values: []string{name, account.Provider.DisplayName(), m.authLabel(account), strings.Join(identities, accountIdentitySeparator), AccountStatusLabel(status)},
		Style:  accountRowStyles[status],
	}
}

// authLabel names how the account authenticates; a PAT shows its token, masked unless revealed.
func (m *AccountsViewModel) authLabel(account domain.Account) string {
	if account.IsOAuth() {
		return account.Auth.DisplayName()
	}
	token := pat.MaskToken(account.Token)
	if account.ID == m.revealedID {
		token = account.Token
	}
	return account.Auth.DisplayName() + " " + token
}

func (m *AccountsViewModel) indexOf(id string) int {
	return slices.IndexFunc(m.accounts, func(account domain.Account) bool { return account.ID == id })
}
