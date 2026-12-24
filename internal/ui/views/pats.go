package views

import (
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/pat"
	"github.com/jaforsgren/LGTMFaster/internal/ui/theme"
)

// patRowSeparator separates the cells of a PAT manager row.
const patRowSeparator = "  "

// PATItem is one PAT manager row, the same row cmdban's PAT manager shows.
type PATItem struct {
	pat      domain.PAT
	revealed bool
}

func (i PATItem) FilterValue() string { return i.pat.Name }
func (i PATItem) Title() string {
	row := pat.NewRow(patEntry(i.pat), i.pat.IsSelected, i.pat.IsPrimary, i.revealed)
	return strings.Join([]string{row.Marker, row.Name, row.Detail, row.Token}, patRowSeparator)
}
func (i PATItem) Description() string { return "" }

func patEntry(p domain.PAT) pat.Entry {
	return pat.Entry{ID: p.ID, Name: p.Name, Token: p.Token, Provider: string(p.Provider), Organization: p.Organization, Username: p.Username}
}

type PATMode int

const (
	PATModeList PATMode = iota
	PATModeAdd
	PATModeEdit
)

type PATsViewModel struct {
	list              list.Model
	Mode              PATMode
	nameInput         textinput.Model
	tokenInput        textinput.Model
	providerInput     textinput.Model
	usernameInput     textinput.Model
	organizationInput textinput.Model
	inputFocus        int
	width             int
	height            int
	editingPAT        *domain.PAT
	pats              []domain.PAT
	revealedID        string
}

func NewPATsView() *PATsViewModel {
	items := []list.Item{}
	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = false
	delegate.SetSpacing(0)
	l := list.New(items, delegate, 0, 0)
	l.Title = pat.ManagerTitle
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)

	nameInput := textinput.New()
	nameInput.Placeholder = "PAT Name"
	nameInput.CharLimit = 50

	tokenInput := textinput.New()
	tokenInput.Placeholder = "Token"
	tokenInput.CharLimit = 256
	tokenInput.EchoMode = textinput.EchoPassword

	providerInput := textinput.New()
	providerInput.Placeholder = "Provider (github/azuredevops)"
	providerInput.CharLimit = 20

	usernameInput := textinput.New()
	usernameInput.Placeholder = "Username"
	usernameInput.CharLimit = 50

	organizationInput := textinput.New()
	organizationInput.Placeholder = "Organization (for Azure DevOps)"
	organizationInput.CharLimit = 100

	return &PATsViewModel{
		list:              l,
		Mode:              PATModeList,
		nameInput:         nameInput,
		tokenInput:        tokenInput,
		providerInput:     providerInput,
		usernameInput:     usernameInput,
		organizationInput: organizationInput,
		inputFocus:        0,
	}
}

func (m *PATsViewModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.list.SetSize(width, height)
}

func (m *PATsViewModel) SetPATs(pats []domain.PAT) {
	m.pats = pats
	m.refreshItems()
}

// ToggleReveal shows or hides the selected PAT's token.
func (m *PATsViewModel) ToggleReveal() {
	selected := m.GetSelectedPAT()
	if selected == nil {
		return
	}
	if m.revealedID == selected.ID {
		m.revealedID = ""
	} else {
		m.revealedID = selected.ID
	}
	m.refreshItems()
}

func (m *PATsViewModel) refreshItems() {
	items := make([]list.Item, len(m.pats))
	for i, p := range m.pats {
		items[i] = PATItem{pat: p, revealed: p.ID == m.revealedID}
	}
	m.list.SetItems(items)
}

func (m *PATsViewModel) EnterAddMode() {
	m.Mode = PATModeAdd
	m.editingPAT = nil
	m.inputFocus = 0
	m.nameInput.Focus()
	m.nameInput.SetValue("")
	m.tokenInput.SetValue("")
	m.providerInput.SetValue("")
	m.usernameInput.SetValue("")
	m.organizationInput.SetValue("")
}

func (m *PATsViewModel) EnterEditMode(pat domain.PAT) {
	m.Mode = PATModeEdit
	m.editingPAT = &pat
	m.inputFocus = 0
	m.nameInput.Focus()
	m.nameInput.SetValue(pat.Name)
	m.tokenInput.SetValue(pat.Token)
	m.providerInput.SetValue(string(pat.Provider))
	m.usernameInput.SetValue(pat.Username)
	m.organizationInput.SetValue(pat.Organization)
}

func (m *PATsViewModel) ExitEditMode() {
	m.Mode = PATModeList
	m.editingPAT = nil
	m.nameInput.Blur()
	m.tokenInput.Blur()
	m.providerInput.Blur()
	m.usernameInput.Blur()
	m.organizationInput.Blur()
}

func (m *PATsViewModel) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd

	if m.Mode == PATModeAdd || m.Mode == PATModeEdit {
		return m.updateFormMode(msg)
	}

	previous := m.list.Index()
	m.list, cmd = m.list.Update(msg)
	if m.list.Index() != previous && m.revealedID != "" {
		m.revealedID = ""
		m.refreshItems()
	}
	return cmd
}

func (m *PATsViewModel) updateFormMode(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "down":
			m.nextInput()
			return nil
		case "shift+tab", "up":
			m.prevInput()
			return nil
		}
	}

	switch m.inputFocus {
	case 0:
		m.nameInput, cmd = m.nameInput.Update(msg)
	case 1:
		m.tokenInput, cmd = m.tokenInput.Update(msg)
	case 2:
		m.providerInput, cmd = m.providerInput.Update(msg)
	case 3:
		m.usernameInput, cmd = m.usernameInput.Update(msg)
	case 4:
		m.organizationInput, cmd = m.organizationInput.Update(msg)
	}

	return cmd
}

func (m *PATsViewModel) nextInput() {
	m.blurAll()
	m.inputFocus = (m.inputFocus + 1) % 5
	m.focusCurrent()
}

func (m *PATsViewModel) prevInput() {
	m.blurAll()
	m.inputFocus = (m.inputFocus - 1 + 5) % 5
	m.focusCurrent()
}

func (m *PATsViewModel) blurAll() {
	m.nameInput.Blur()
	m.tokenInput.Blur()
	m.providerInput.Blur()
	m.usernameInput.Blur()
	m.organizationInput.Blur()
}

func (m *PATsViewModel) focusCurrent() {
	switch m.inputFocus {
	case 0:
		m.nameInput.Focus()
	case 1:
		m.tokenInput.Focus()
	case 2:
		m.providerInput.Focus()
	case 3:
		m.usernameInput.Focus()
	case 4:
		m.organizationInput.Focus()
	}
}

func (m *PATsViewModel) GetPATData() domain.PAT {
	pat := domain.PAT{
		Name:         m.nameInput.Value(),
		Token:        m.tokenInput.Value(),
		Provider:     domain.ProviderType(m.providerInput.Value()),
		Username:     m.usernameInput.Value(),
		Organization: m.organizationInput.Value(),
	}

	if m.Mode == PATModeEdit && m.editingPAT != nil {
		pat.ID = m.editingPAT.ID
		pat.IsActive = m.editingPAT.IsActive
	}

	return pat
}

func (m *PATsViewModel) GetSelectedPAT() *domain.PAT {
	item := m.list.SelectedItem()
	if item == nil {
		return nil
	}

	patItem, ok := item.(PATItem)
	if !ok {
		return nil
	}

	return &patItem.pat
}

func (m *PATsViewModel) View() string {
	if m.Mode == PATModeAdd || m.Mode == PATModeEdit {
		return m.viewFormMode()
	}
	return m.viewListMode()
}

func (m *PATsViewModel) viewListMode() string {
	if len(m.pats) == 0 {
		return m.list.Styles.Title.Render(pat.ManagerTitle) + "\n\n" + lipgloss.NewStyle().Foreground(theme.ColorMuted).Italic(true).Render(pat.EmptyMessage)
	}
	return m.list.View()
}

func (m *PATsViewModel) viewFormMode() string {
	var b strings.Builder

	titleText := "Add New PAT\n\n"
	if m.Mode == PATModeEdit {
		titleText = "Edit PAT\n\n"
	}

	title := lipgloss.NewStyle().
		Foreground(theme.ColorAccent).
		Bold(true).
		Render(titleText)

	b.WriteString(title)
	b.WriteString("Name:\n")
	b.WriteString(m.nameInput.View() + "\n\n")
	b.WriteString("Token:\n")
	b.WriteString(m.tokenInput.View() + "\n\n")
	b.WriteString("Provider:\n")
	b.WriteString(m.providerInput.View() + "\n\n")
	b.WriteString("Username:\n")
	b.WriteString(m.usernameInput.View() + "\n\n")
	b.WriteString("Organization:\n")
	b.WriteString(m.organizationInput.View() + "\n\n")

	help := lipgloss.NewStyle().
		Foreground(theme.ColorMuted).
		Italic(true).
		Render("Tab: Next | Shift+Tab: Previous | Enter: Save | Esc: Cancel")

	b.WriteString(help)

	return b.String()
}
