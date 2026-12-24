package views

import (
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
	"github.com/jaforsgren/LGTMFaster/internal/ui/theme"
)

// LoginStep is where adding an account is.
type LoginStep int

const (
	LoginStepChooseProvider LoginStep = iota
	LoginStepChooseMethod
	LoginStepStarting
	LoginStepAuthorizing
	LoginStepChooseOrganizations
	LoginStepConnecting
	LoginStepPATForm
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

// LoginMethod is an entry in the menu of ways to authenticate with the chosen provider.
type LoginMethod int

const (
	LoginMethodBrowser LoginMethod = iota
	LoginMethodPAT
	LoginMethodBack
	loginMethodCount
)

// LoginButton is a button under the device code.
type LoginButton int

const (
	LoginButtonOpenBrowser LoginButton = iota
	LoginButtonCancel
	loginButtonCount
)

// The PAT form's fields, in focus order; the organization only applies to Azure DevOps.
const (
	patFieldName = iota
	patFieldToken
	patFieldUsername
	patFieldOrganization
	patFieldCount
)

const (
	appTitle                = "LGTMFaster"
	loginWelcomeText        = "Welcome to LGTMFaster!"
	loginConnectText        = "Connect an account to get started."
	loginAddText            = "Add an account."
	loginMethodText         = "How do you want to authenticate?"
	loginWaitingText        = "Waiting for authorization..."
	loginStartingText       = "Requesting a sign-in code..."
	loginConnectingText     = "Signed in. Connecting..."
	loginOrgsLoadingText    = "Looking up your organizations..."
	loginOrgsChooseText     = "Choose the organizations to use (space toggles, enter confirms):"
	loginOrgsTypeText       = "No organizations were found. Type the organization name:"
	loginRetryText          = "enter: try again | esc: back"
	loginPATHelpText        = "tab/shift+tab: move | enter: save | esc: back"
	loginOrganizationLimit  = 100
	loginOrganizationPrompt = "organization"
	loginCheckboxOn         = "[x] "
	loginCheckboxOff        = "[ ] "
	loginOrgsChromeRows     = 6
	patNameLimit            = 50
	patTokenLimit           = 256
	patUsernameLimit        = 50
	choiceIndent            = "  "
)

var (
	ErrPATNameMissing         = errors.New("give the PAT a name")
	ErrPATTokenMissing        = errors.New("paste the token")
	ErrPATOrganizationMissing = errors.New("the organization is required for Azure DevOps PATs")

	loginTitleStyle    = lipgloss.NewStyle().Foreground(theme.ColorAccent).Bold(true)
	loginTextStyle     = lipgloss.NewStyle().Foreground(theme.ColorTextBright)
	loginMutedStyle    = lipgloss.NewStyle().Foreground(theme.ColorFaint)
	loginNoticeStyle   = lipgloss.NewStyle().Foreground(theme.ColorLabel)
	loginErrorStyle    = lipgloss.NewStyle().Foreground(theme.ColorAlert).Bold(true)
	loginCodeStyle     = lipgloss.NewStyle().Foreground(theme.ColorFocus).Bold(true)
	loginButtonStyle   = lipgloss.NewStyle().Foreground(theme.ColorText)
	loginFocusedButton = lipgloss.NewStyle().Foreground(theme.ColorSelected).Background(theme.ColorAccent).Bold(true)
	loginLabelStyle    = lipgloss.NewStyle().Foreground(theme.ColorLabel)
)

// LoginViewModel adds an account: choose a provider, then sign in through the browser (authorize
// the shown code, and for Azure DevOps pick the organizations) or fill in a personal access token.
// The PAT form also edits an existing PAT account.
type LoginViewModel struct {
	step          LoginStep
	welcome       bool
	notice        string
	choices       []LoginChoice
	cursor        int
	method        LoginMethod
	provider      domain.ProviderType
	verification  string
	userCode      string
	button        LoginButton
	organizations []string
	chosen        map[string]bool
	orgCursor     kit.ListCursor
	orgInput      textinput.Model
	patInputs     []textinput.Model
	patFocus      int
	editing       *domain.Account
	errorMessage  string
	width         int
	height        int
}

func NewLoginView() *LoginViewModel {
	input := textinput.New()
	input.Placeholder = loginOrganizationPrompt
	input.CharLimit = loginOrganizationLimit
	return &LoginViewModel{orgInput: input, orgCursor: kit.NewListCursor(), chosen: map[string]bool{}, patInputs: newPATInputs()}
}

func newPATInputs() []textinput.Model {
	inputs := make([]textinput.Model, patFieldCount)
	for field, setup := range map[int]struct {
		placeholder string
		limit       int
	}{
		patFieldName:         {"Name", patNameLimit},
		patFieldToken:        {"Token", patTokenLimit},
		patFieldUsername:     {"Username", patUsernameLimit},
		patFieldOrganization: {"Organization", loginOrganizationLimit},
	} {
		input := textinput.New()
		input.Placeholder = setup.placeholder
		input.CharLimit = setup.limit
		inputs[field] = input
	}
	inputs[patFieldToken].EchoMode = textinput.EchoPassword
	return inputs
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
	m.blurInputs()
}

// ShowMethods asks how to authenticate with the provider.
func (m *LoginViewModel) ShowMethods(provider domain.ProviderType) {
	m.step = LoginStepChooseMethod
	m.provider = provider
	m.method = LoginMethodBrowser
	m.errorMessage = ""
}

func (m *LoginViewModel) ShowStarting(provider domain.ProviderType) {
	m.step = LoginStepStarting
	m.provider = provider
	m.errorMessage = ""
}

func (m *LoginViewModel) ShowConnecting(provider domain.ProviderType) {
	m.step = LoginStepConnecting
	m.provider = provider
	m.blurInputs()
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

// ShowPATForm opens the PAT form for a new account of the provider, or filled in with the
// account to edit when editing is not nil.
func (m *LoginViewModel) ShowPATForm(provider domain.ProviderType, editing *domain.Account) {
	m.step = LoginStepPATForm
	m.provider = provider
	m.editing = editing
	m.errorMessage = ""
	values := make([]string, patFieldCount)
	if editing != nil {
		values[patFieldName], values[patFieldToken] = editing.Name, editing.Token
		values[patFieldUsername], values[patFieldOrganization] = editing.Username, editing.Organization
	}
	for field := range m.patInputs {
		m.patInputs[field].SetValue(values[field])
	}
	m.focusPATField(patFieldName)
}

func (m *LoginViewModel) ShowError(provider domain.ProviderType, message string) {
	m.step = LoginStepFailed
	m.provider = provider
	m.errorMessage = message
	m.blurInputs()
}

// ShowPATError keeps the PAT form open with what is wrong with it.
func (m *LoginViewModel) ShowPATError(message string) {
	m.errorMessage = message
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

func (m *LoginViewModel) SelectedMethod() LoginMethod {
	return m.method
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
	case LoginStepChooseMethod:
		if m.method > 0 {
			m.method--
		}
	case LoginStepChooseOrganizations:
		m.orgCursor.MoveUp()
	}
}

func (m *LoginViewModel) MoveDown() {
	switch m.step {
	case LoginStepChooseProvider:
		m.cursor = min(len(m.choices)-1, m.cursor+1)
	case LoginStepChooseMethod:
		if m.method < loginMethodCount-1 {
			m.method++
		}
	case LoginStepChooseOrganizations:
		m.orgCursor.MoveDown(len(m.organizations))
	}
}

// IsTypingOrganization reports whether keys go to the organization name input.
func (m *LoginViewModel) IsTypingOrganization() bool {
	return m.step == LoginStepChooseOrganizations && m.orgInput.Focused()
}

// IsEditingPAT reports whether keys go to the PAT form.
func (m *LoginViewModel) IsEditingPAT() bool {
	return m.step == LoginStepPATForm
}

func (m *LoginViewModel) UpdateOrganizationInput(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.orgInput, cmd = m.orgInput.Update(msg)
	return cmd
}

// UpdatePATForm moves between the fields on tab/shift+tab (and down/up) and types into the
// focused one otherwise.
func (m *LoginViewModel) UpdatePATForm(msg tea.Msg) tea.Cmd {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "tab", "down":
			m.focusPATField(m.nextPATField(1))
			return nil
		case "shift+tab", "up":
			m.focusPATField(m.nextPATField(-1))
			return nil
		}
	}
	var cmd tea.Cmd
	m.patInputs[m.patFocus], cmd = m.patInputs[m.patFocus].Update(msg)
	return cmd
}

// PATAccount is the account the PAT form describes: the edited one with its new values, or a new
// one without an ID.
func (m *LoginViewModel) PATAccount() (domain.Account, error) {
	account := domain.Account{}
	if m.editing != nil {
		account = *m.editing
	}
	account.Auth = domain.AuthMethodPAT
	account.Provider = m.provider
	account.Name = strings.TrimSpace(m.patInputs[patFieldName].Value())
	account.Token = strings.TrimSpace(m.patInputs[patFieldToken].Value())
	account.Username = strings.TrimSpace(m.patInputs[patFieldUsername].Value())
	account.Organization = ""
	if m.asksOrganization() {
		account.Organization = strings.TrimSpace(m.patInputs[patFieldOrganization].Value())
	}

	switch {
	case account.Name == "":
		return account, ErrPATNameMissing
	case account.Token == "":
		return account, ErrPATTokenMissing
	case m.asksOrganization() && account.Organization == "":
		return account, ErrPATOrganizationMissing
	}
	return account, nil
}

// IsEditingExistingPAT reports whether the PAT form edits an account rather than adds one.
func (m *LoginViewModel) IsEditingExistingPAT() bool {
	return m.editing != nil
}

func (m *LoginViewModel) asksOrganization() bool {
	return m.provider == domain.ProviderAzureDevOps
}

// nextPATField steps through the fields the provider asks for, wrapping around.
func (m *LoginViewModel) nextPATField(step int) int {
	field := m.patFocus
	for {
		field = (field + step + patFieldCount) % patFieldCount
		if field != patFieldOrganization || m.asksOrganization() {
			return field
		}
	}
}

func (m *LoginViewModel) focusPATField(field int) {
	m.blurInputs()
	m.patFocus = field
	m.patInputs[field].Focus()
}

func (m *LoginViewModel) blurInputs() {
	m.orgInput.Blur()
	for field := range m.patInputs {
		m.patInputs[field].Blur()
	}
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
	case LoginStepChooseMethod:
		m.renderMethods(&b)
	case LoginStepStarting:
		m.renderProgress(&b, loginStartingText)
	case LoginStepConnecting:
		m.renderProgress(&b, loginConnectingText)
	case LoginStepAuthorizing:
		m.renderDeviceCode(&b)
	case LoginStepChooseOrganizations:
		m.renderOrganizations(&b)
	case LoginStepPATForm:
		m.renderPATForm(&b)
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

func renderChoice(b *strings.Builder, label string, selected bool) {
	marker, style := kit.UnselectedRowMarker, listRowStyle
	if selected {
		marker, style = kit.SelectedRowMarker, listSelectedRowStyle
	}
	b.WriteString(choiceIndent + style.Render(marker+label))
	b.WriteString("\n")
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
		renderChoice(b, m.choiceLabel(choice), i == m.cursor)
	}
}

func (m *LoginViewModel) choiceLabel(choice LoginChoice) string {
	switch choice {
	case LoginChoiceGitHub:
		return domain.ProviderGitHub.DisplayName()
	case LoginChoiceAzureDevOps:
		return domain.ProviderAzureDevOps.DisplayName()
	case LoginChoiceManageAccounts:
		return "Manage accounts"
	}
	if m.welcome {
		return "Quit"
	}
	return "Cancel"
}

func (m *LoginViewModel) renderMethods(b *strings.Builder) {
	m.renderHeading(b)
	b.WriteString(loginTextStyle.Render(loginMethodText))
	b.WriteString("\n\n")
	for method := range loginMethodCount {
		if method == LoginMethodBack {
			b.WriteString("\n")
		}
		renderChoice(b, methodLabel(method), method == m.method)
	}
}

func methodLabel(method LoginMethod) string {
	switch method {
	case LoginMethodBrowser:
		return "Sign in with the browser (OAuth)"
	case LoginMethodPAT:
		return "Use a personal access token"
	}
	return "Back"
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
			marker, style := kit.UnselectedRowMarker, listRowStyle
			if i == m.orgCursor.Index() {
				marker, style = kit.SelectedRowMarker, listSelectedRowStyle
			}
			b.WriteString(style.Render(marker + checkbox + m.organizations[i]))
			b.WriteString("\n")
		}
	}
}

func (m *LoginViewModel) renderPATForm(b *strings.Builder) {
	title := "Add a " + m.provider.DisplayName() + " personal access token"
	if m.editing != nil {
		title = "Edit " + m.editing.Name
	}
	b.WriteString(loginTitleStyle.Render(title))
	b.WriteString("\n\n")
	for field, label := range []string{"Name", "Token", "Username", "Organization"} {
		if field == patFieldOrganization && !m.asksOrganization() {
			continue
		}
		b.WriteString(loginLabelStyle.Render(label + ":"))
		b.WriteString("\n")
		b.WriteString(m.patInputs[field].View())
		b.WriteString("\n\n")
	}
	if m.errorMessage != "" {
		b.WriteString(loginErrorStyle.Render(m.errorMessage))
		b.WriteString("\n\n")
	}
	b.WriteString(loginMutedStyle.Render(loginPATHelpText))
}
