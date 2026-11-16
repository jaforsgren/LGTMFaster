package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

// LoginStep is where a sign-in is.
type LoginStep int

const (
	LoginStepChooseProvider LoginStep = iota
	LoginStepStarting
	LoginStepAuthorizing
	LoginStepChooseOrganizations
	LoginStepConnecting
	LoginStepFailed
)

// LoginChoice is an entry in the provider menu.
type LoginChoice int

const (
	LoginChoiceGitHub LoginChoice = iota
	LoginChoiceAzureDevOps
	LoginChoiceManageAccounts
	// LoginChoiceLeave quits on the welcome screen and goes back otherwise.
	LoginChoiceLeave
)

// LoginButton is a button under the device code.
type LoginButton int

const (
	LoginButtonOpenBrowser LoginButton = iota
	LoginButtonCancel
	loginButtonCount
)

const (
	appTitle                = "LGTMFaster"
	loginWelcomeText        = "Welcome to LGTMFaster!"
	loginConnectText        = "Connect an account to get started."
	loginAddText            = "Add an account."
	loginWaitingText        = "Waiting for authorization..."
	loginStartingText       = "Requesting a sign-in code..."
	loginConnectingText     = "Signed in. Connecting..."
	loginOrgsLoadingText    = "Looking up your organizations..."
	loginOrgsChooseText     = "Choose the organizations to use (space toggles, enter confirms):"
	loginOrgsTypeText       = "No organizations were found. Type the organization name:"
	loginRetryText          = "enter: try again | esc: back"
	loginOrganizationLimit  = 100
	loginOrganizationPrompt = "organization"
	loginCheckboxOn         = "[x] "
	loginCheckboxOff        = "[ ] "
	loginOrgsChromeRows     = 6
)

var (
	loginTitleStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#7C3AED")).Bold(true)
	loginTextStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("15"))
	loginMutedStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	loginNoticeStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	loginErrorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
	loginCodeStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Bold(true)
	loginButtonStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("7"))
	loginFocusedButton = lipgloss.NewStyle().Foreground(lipgloss.Color("0")).Background(lipgloss.Color("#7C3AED")).Bold(true)
)

// LoginViewModel walks the user through a device sign-in: choose a provider, authorize the shown
// code in the browser, and for Azure DevOps pick the organizations to use.
type LoginViewModel struct {
	step          LoginStep
	welcome       bool
	notice        string
	choices       []LoginChoice
	cursor        int
	provider      domain.ProviderType
	verification  string
	userCode      string
	button        LoginButton
	organizations []string
	chosen        map[string]bool
	orgCursor     listCursor
	orgInput      textinput.Model
	errorMessage  string
	width         int
	height        int
}

func NewLoginView() *LoginViewModel {
	input := textinput.New()
	input.Placeholder = loginOrganizationPrompt
	input.CharLimit = loginOrganizationLimit
	return &LoginViewModel{orgInput: input, orgCursor: newListCursor(), chosen: map[string]bool{}}
}

func (m *LoginViewModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.orgCursor.SetVisibleRows(height - loginOrgsChromeRows)
}

// ShowProviders opens the provider menu. welcome is the first-run screen, which offers Quit instead
// of going back; canManageAccounts adds an entry for accounts that need to sign in again.
func (m *LoginViewModel) ShowProviders(welcome, canManageAccounts bool, notice string) {
	m.step = LoginStepChooseProvider
	m.welcome = welcome
	m.notice = notice
	m.choices = []LoginChoice{LoginChoiceGitHub, LoginChoiceAzureDevOps}
	if canManageAccounts {
		m.choices = append(m.choices, LoginChoiceManageAccounts)
	}
	m.choices = append(m.choices, LoginChoiceLeave)
	m.cursor = 0
	m.errorMessage = ""
	m.orgInput.Blur()
}

func (m *LoginViewModel) ShowStarting(provider domain.ProviderType) {
	m.step = LoginStepStarting
	m.provider = provider
	m.errorMessage = ""
}

func (m *LoginViewModel) ShowConnecting(provider domain.ProviderType) {
	m.step = LoginStepConnecting
	m.provider = provider
	m.orgInput.Blur()
}

func (m *LoginViewModel) ShowDeviceCode(provider domain.ProviderType, verificationURL, userCode string) {
	m.step = LoginStepAuthorizing
	m.provider = provider
	m.verification = verificationURL
	m.userCode = userCode
	m.button = LoginButtonOpenBrowser
}

// ShowOrganizationsLoading waits for the organizations; ShowOrganizations then lists them, or asks
// for a name when none were found.
func (m *LoginViewModel) ShowOrganizationsLoading() {
	m.step = LoginStepChooseOrganizations
	m.organizations = nil
	m.chosen = map[string]bool{}
	m.orgInput.Blur()
}

func (m *LoginViewModel) ShowOrganizations(organizations []string) {
	m.step = LoginStepChooseOrganizations
	m.organizations = organizations
	m.chosen = map[string]bool{}
	m.orgCursor.Reset()
	m.orgInput.SetValue("")
	if len(organizations) == 0 {
		m.orgInput.Focus()
	}
}

func (m *LoginViewModel) ShowError(provider domain.ProviderType, message string) {
	m.step = LoginStepFailed
	m.provider = provider
	m.errorMessage = message
	m.orgInput.Blur()
}

func (m *LoginViewModel) Step() LoginStep {
	return m.step
}

// Provider is the provider being signed in to, or retried after a failure.
func (m *LoginViewModel) Provider() domain.ProviderType {
	return m.provider
}

func (m *LoginViewModel) IsWelcome() bool {
	return m.welcome
}

func (m *LoginViewModel) VerificationURL() string {
	return m.verification
}

func (m *LoginViewModel) SelectedChoice() LoginChoice {
	if m.cursor < 0 || m.cursor >= len(m.choices) {
		return LoginChoiceLeave
	}
	return m.choices[m.cursor]
}

func (m *LoginViewModel) SelectedButton() LoginButton {
	return m.button
}

func (m *LoginViewModel) NextButton() {
	m.button = (m.button + 1) % loginButtonCount
}

func (m *LoginViewModel) PrevButton() {
	m.button = (m.button + loginButtonCount - 1) % loginButtonCount
}

func (m *LoginViewModel) MoveUp() {
	switch m.step {
	case LoginStepChooseProvider:
		m.cursor = max(0, m.cursor-1)
	case LoginStepChooseOrganizations:
		m.orgCursor.MoveUp()
	}
}

func (m *LoginViewModel) MoveDown() {
	switch m.step {
	case LoginStepChooseProvider:
		m.cursor = min(len(m.choices)-1, m.cursor+1)
	case LoginStepChooseOrganizations:
		m.orgCursor.MoveDown(len(m.organizations))
	}
}

// IsTypingOrganization reports whether keys go to the organization name input.
func (m *LoginViewModel) IsTypingOrganization() bool {
	return m.step == LoginStepChooseOrganizations && m.orgInput.Focused()
}

func (m *LoginViewModel) UpdateOrganizationInput(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.orgInput, cmd = m.orgInput.Update(msg)
	return cmd
}

func (m *LoginViewModel) ToggleOrganization() {
	index := m.orgCursor.Index()
	if index < 0 || index >= len(m.organizations) {
		return
	}
	name := m.organizations[index]
	m.chosen[name] = !m.chosen[name]
}

// ChosenOrganizations are the toggled organizations in list order, else the one under the cursor,
// else the typed name.
func (m *LoginViewModel) ChosenOrganizations() []string {
	if m.orgInput.Focused() {
		if name := strings.TrimSpace(m.orgInput.Value()); name != "" {
			return []string{name}
		}
		return nil
	}
	var chosen []string
	for _, name := range m.organizations {
		if m.chosen[name] {
			chosen = append(chosen, name)
		}
	}
	if len(chosen) == 0 {
		if index := m.orgCursor.Index(); index >= 0 && index < len(m.organizations) {
			chosen = []string{m.organizations[index]}
		}
	}
	return chosen
}

func (m *LoginViewModel) View() string {
	var b strings.Builder
	b.WriteString(loginTitleStyle.Render(appTitle))
	b.WriteString("\n\n")

	switch m.step {
	case LoginStepChooseProvider:
		m.renderProviders(&b)
	case LoginStepStarting:
		m.renderProgress(&b, loginStartingText)
	case LoginStepConnecting:
		m.renderProgress(&b, loginConnectingText)
	case LoginStepAuthorizing:
		m.renderDeviceCode(&b)
	case LoginStepChooseOrganizations:
		m.renderOrganizations(&b)
	case LoginStepFailed:
		m.renderHeading(&b)
		b.WriteString(loginErrorStyle.Render(m.errorMessage))
		b.WriteString("\n\n")
		b.WriteString(loginMutedStyle.Render(loginRetryText))
	}
	return b.String()
}

// renderHeading names the provider being connected.
func (m *LoginViewModel) renderHeading(b *strings.Builder) {
	b.WriteString(loginTitleStyle.Render("Connect " + m.provider.DisplayName()))
	b.WriteString("\n\n")
}

func (m *LoginViewModel) renderProgress(b *strings.Builder, text string) {
	m.renderHeading(b)
	b.WriteString(loginMutedStyle.Render(text))
}

func (m *LoginViewModel) renderProviders(b *strings.Builder) {
	if m.welcome {
		b.WriteString(loginTextStyle.Render(loginWelcomeText))
		b.WriteString("\n\n")
		b.WriteString(loginTextStyle.Render(loginConnectText))
	} else {
		b.WriteString(loginTextStyle.Render(loginAddText))
	}
	b.WriteString("\n\n")
	if m.notice != "" {
		b.WriteString(loginNoticeStyle.Render(m.notice))
		b.WriteString("\n\n")
	}

	for i, choice := range m.choices {
		if choice == LoginChoiceLeave {
			b.WriteString("\n")
		}
		marker := unselectedRowMarker
		style := listRowStyle
		if i == m.cursor {
			marker = selectedRowMarker
			style = listSelectedRowStyle
		}
		b.WriteString("  " + style.Render(marker+m.choiceLabel(choice)))
		b.WriteString("\n")
	}
}

func (m *LoginViewModel) choiceLabel(choice LoginChoice) string {
	switch choice {
	case LoginChoiceGitHub:
		return "Login with " + domain.ProviderGitHub.DisplayName()
	case LoginChoiceAzureDevOps:
		return "Login with " + domain.ProviderAzureDevOps.DisplayName()
	case LoginChoiceManageAccounts:
		return "Manage accounts"
	}
	if m.welcome {
		return "Quit"
	}
	return "Cancel"
}

func (m *LoginViewModel) renderDeviceCode(b *strings.Builder) {
	m.renderHeading(b)
	b.WriteString(loginTextStyle.Render("1. Open " + m.verification))
	b.WriteString("\n")
	b.WriteString(loginTextStyle.Render("2. Enter code: ") + loginCodeStyle.Render(m.userCode))
	b.WriteString("\n")
	b.WriteString(loginTextStyle.Render("3. Authorize LGTMFaster"))
	b.WriteString("\n\n")
	b.WriteString(m.renderButton(LoginButtonOpenBrowser, "Open Browser") + "   " + m.renderButton(LoginButtonCancel, "Cancel"))
	b.WriteString("\n\n")
	b.WriteString(loginMutedStyle.Render(loginWaitingText))
}

func (m *LoginViewModel) renderButton(button LoginButton, label string) string {
	text := fmt.Sprintf("[%s]", label)
	if m.button == button {
		return loginFocusedButton.Render(text)
	}
	return loginButtonStyle.Render(text)
}

func (m *LoginViewModel) renderOrganizations(b *strings.Builder) {
	m.renderHeading(b)

	switch {
	case m.orgInput.Focused():
		b.WriteString(loginTextStyle.Render(loginOrgsTypeText))
		b.WriteString("\n\n")
		b.WriteString(m.orgInput.View())
	case m.organizations == nil:
		b.WriteString(loginMutedStyle.Render(loginOrgsLoadingText))
	default:
		b.WriteString(loginTextStyle.Render(loginOrgsChooseText))
		b.WriteString("\n\n")
		start, end := m.orgCursor.VisibleRange(len(m.organizations))
		for i := start; i < end; i++ {
			checkbox := loginCheckboxOff
			if m.chosen[m.organizations[i]] {
				checkbox = loginCheckboxOn
			}
			marker, style := unselectedRowMarker, listRowStyle
			if i == m.orgCursor.Index() {
				marker, style = selectedRowMarker, listSelectedRowStyle
			}
			b.WriteString(style.Render(marker + checkbox + m.organizations[i]))
			b.WriteString("\n")
		}
	}
}
