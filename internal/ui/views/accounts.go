package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

const (
	accountsTitle               = "Accounts"
	accountProviderColumnWidth  = 14
	accountStatusColumnWidth    = 18
	accountNameColumnMinWidth   = 16
	accountIdentityColumnWidth  = 32
	accountActiveIcon           = "●"
	accountInactiveIcon         = "○"
	accountPrimarySuffix        = " (primary)"
	accountsConfirmRows         = 2
	accountsEmptyMessage        = "No accounts connected. Press a to add one."
	accountDisconnectPromptText = "Disconnect %s? Its credentials are removed from this computer."
)

var (
	accountActiveColor   = lipgloss.Color("10")
	accountInactiveColor = lipgloss.Color("8")
	accountConfirmStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
	accountProblemStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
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

// AccountsViewModel lists the signed-in accounts: ● marks the active ones, whose pull requests and
// pipelines are loaded, and each row shows how far its sign-in got this session.
type AccountsViewModel struct {
	accounts   []domain.Account
	statuses   map[string]domain.AccountStatus
	cursor     listCursor
	confirming *domain.Account
	width      int
	height     int
}

func NewAccountsView() *AccountsViewModel {
	return &AccountsViewModel{cursor: newListCursor(), statuses: map[string]domain.AccountStatus{}}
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
}

func (m *AccountsViewModel) MoveDown() {
	m.cursor.MoveDown(len(m.accounts))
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
	b.WriteString(renderListTitle(accountsTitle))
	b.WriteString("\n\n")

	if len(m.accounts) == 0 {
		b.WriteString(listMutedStyle.Render(accountsEmptyMessage))
		return b.String()
	}

	columns := m.columns()
	b.WriteString(renderListRows(columns, len(m.accounts), m.cursor, m.row))

	if m.confirming != nil {
		b.WriteString("\n")
		b.WriteString(accountConfirmStyle.Render(fmt.Sprintf(accountDisconnectPromptText, m.confirming.Name)))
	}
	return b.String()
}

func (m *AccountsViewModel) columns() []listColumn {
	fixed := accountProviderColumnWidth + accountIdentityColumnWidth + accountStatusColumnWidth
	return []listColumn{
		{title: "ACCOUNT", width: flexColumnWidth(m.width, fixed, accountNameColumnMinWidth)},
		{title: "PROVIDER", width: accountProviderColumnWidth},
		{title: "SIGNED IN AS", width: accountIdentityColumnWidth},
		{title: "STATUS", width: accountStatusColumnWidth},
	}
}

func (m *AccountsViewModel) row(index int) listRow {
	account := m.accounts[index]
	icon := renderListIcon(accountInactiveIcon, accountInactiveColor)
	if account.IsSelected {
		icon = renderListIcon(accountActiveIcon, accountActiveColor)
	}

	name := account.Name
	if account.IsPrimary {
		name += accountPrimarySuffix
	}
	identity := account.Username
	if account.Organization != "" {
		identity = account.Organization + breadcrumbSeparator + account.Username
	}

	status := m.statuses[account.ID]
	if status == "" {
		status = domain.AccountStatusInactive
	}
	return listRow{
		icon:   icon,
		values: []string{name, account.Provider.DisplayName(), identity, AccountStatusLabel(status)},
		style:  accountRowStyles[status],
	}
}

func (m *AccountsViewModel) indexOf(id string) int {
	for i, account := range m.accounts {
		if account.ID == id {
			return i
		}
	}
	return -1
}
