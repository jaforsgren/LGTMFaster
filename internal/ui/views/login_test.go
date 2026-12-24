package views

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
)

func TestLoginView_WelcomeOffersBothProvidersAndQuit(t *testing.T) {
	m := NewLoginView()
	m.ShowProviders(true, false, "")

	view := ansi.Strip(m.View())
	for _, expected := range []string{loginWelcomeText, "GitHub", "Azure DevOps", "Quit"} {
		if !strings.Contains(view, expected) {
			t.Errorf("expected %q on the welcome screen", expected)
		}
	}
	if strings.Contains(view, "Manage accounts") {
		t.Error("expected no Manage accounts entry without accounts")
	}

	m.MoveDown()
	if m.SelectedChoice() != LoginChoiceAzureDevOps {
		t.Errorf("expected Azure DevOps after moving down, got %v", m.SelectedChoice())
	}
}

func TestLoginView_AddAccountOffersCancel(t *testing.T) {
	m := NewLoginView()
	m.ShowProviders(false, true, "")

	view := ansi.Strip(m.View())
	if !strings.Contains(view, "Cancel") || !strings.Contains(view, "Manage accounts") {
		t.Error("expected Cancel and Manage accounts when adding an account")
	}
}

func TestLoginView_ShowsTheDeviceCodeAndSwitchesButtons(t *testing.T) {
	m := NewLoginView()
	m.ShowDeviceCode(domain.ProviderGitHub, "https://github.com/login/device", "WDJB-MJHT")

	view := ansi.Strip(m.View())
	for _, expected := range []string{"Connect GitHub", "1. Open https://github.com/login/device", "2. Enter code: WDJB-MJHT", "[Open Browser]", "[Cancel]", loginWaitingText} {
		if !strings.Contains(view, expected) {
			t.Errorf("expected %q while authorizing", expected)
		}
	}
	if m.SelectedButton() != LoginButtonOpenBrowser {
		t.Error("expected Open Browser focused first")
	}
	m.NextButton()
	if m.SelectedButton() != LoginButtonCancel {
		t.Error("expected Cancel after switching")
	}
}

func TestLoginView_ChosenOrganizations(t *testing.T) {
	m := NewLoginView()
	m.SetSize(80, 30)
	m.ShowOrganizations([]string{"contoso", "fabrikam", "northwind"})

	if chosen := m.ChosenOrganizations(); len(chosen) != 1 || chosen[0] != "contoso" {
		t.Errorf("expected the organization under the cursor by default, got %v", chosen)
	}

	m.MoveDown()
	m.ToggleOrganization()
	m.MoveDown()
	m.ToggleOrganization()
	if chosen := m.ChosenOrganizations(); len(chosen) != 2 || chosen[0] != "fabrikam" || chosen[1] != "northwind" {
		t.Errorf("expected the toggled organizations, got %v", chosen)
	}
}

func TestLoginView_TypedOrganizationWhenNoneWereFound(t *testing.T) {
	m := NewLoginView()
	m.ShowOrganizations(nil)

	if !m.IsTypingOrganization() {
		t.Fatal("expected the organization name input")
	}
	m.UpdateOrganizationInput(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("contoso")})
	if chosen := m.ChosenOrganizations(); len(chosen) != 1 || chosen[0] != "contoso" {
		t.Errorf("expected the typed organization, got %v", chosen)
	}
}

func TestLoginView_ShowsErrors(t *testing.T) {
	m := NewLoginView()
	m.ShowError(domain.ProviderAzureDevOps, "Authorization was denied in the browser.")

	view := ansi.Strip(m.View())
	if !strings.Contains(view, "Authorization was denied") || !strings.Contains(view, loginRetryText) {
		t.Error("expected the error and how to retry")
	}
}

func typeInto(m *LoginViewModel, text string) {
	m.UpdatePATForm(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)})
}

func nextField(m *LoginViewModel) {
	m.UpdatePATForm(tea.KeyMsg{Type: tea.KeyTab})
}

func TestLoginView_OffersTheBrowserOrAPAT(t *testing.T) {
	m := NewLoginView()
	m.ShowMethods(domain.ProviderGitHub)

	view := ansi.Strip(m.View())
	for _, expected := range []string{"Connect GitHub", methodLabel(LoginMethodBrowser), methodLabel(LoginMethodPAT), methodLabel(LoginMethodBack)} {
		if !strings.Contains(view, expected) {
			t.Errorf("expected %q among the methods", expected)
		}
	}
	m.MoveDown()
	if m.SelectedMethod() != LoginMethodPAT {
		t.Errorf("expected the PAT method after moving down, got %v", m.SelectedMethod())
	}
	m.MoveDown()
	m.MoveDown()
	if m.SelectedMethod() != LoginMethodBack {
		t.Errorf("expected the cursor to stop on Back, got %v", m.SelectedMethod())
	}
}

func TestLoginView_PATFormBuildsAGitHubAccountWithoutAnOrganization(t *testing.T) {
	m := NewLoginView()
	m.ShowPATForm(domain.ProviderGitHub, nil)

	typeInto(m, "personal")
	nextField(m)
	typeInto(m, "ghp_secret")
	nextField(m)
	typeInto(m, "octocat")
	nextField(m)
	if m.patFocus != patFieldName {
		t.Errorf("expected the GitHub form to skip the organization and wrap to the name, got field %d", m.patFocus)
	}

	account, err := m.PATAccount()
	if err != nil {
		t.Fatal(err)
	}
	want := domain.Account{Name: "personal", Auth: domain.AuthMethodPAT, Provider: domain.ProviderGitHub, Token: "ghp_secret", Username: "octocat"}
	if account != want {
		t.Errorf("expected %+v, got %+v", want, account)
	}
	if strings.Contains(ansi.Strip(m.View()), "Organization:") {
		t.Error("expected no organization field for GitHub")
	}
}

func TestLoginView_PATFormValidates(t *testing.T) {
	m := NewLoginView()
	m.ShowPATForm(domain.ProviderAzureDevOps, nil)

	if _, err := m.PATAccount(); err != ErrPATNameMissing {
		t.Errorf("expected the missing name reported, got %v", err)
	}
	typeInto(m, "work")
	if _, err := m.PATAccount(); err != ErrPATTokenMissing {
		t.Errorf("expected the missing token reported, got %v", err)
	}
	nextField(m)
	typeInto(m, "secret")
	if _, err := m.PATAccount(); err != ErrPATOrganizationMissing {
		t.Errorf("expected Azure DevOps to need the organization, got %v", err)
	}
}

func TestLoginView_PATFormEditsAnAccountKeepingItsIdentity(t *testing.T) {
	existing := domain.Account{ID: "pat-1", Name: "work", Auth: domain.AuthMethodPAT, Provider: domain.ProviderAzureDevOps, Token: "old", Organization: "contoso", IsSelected: true, IsPrimary: true}
	m := NewLoginView()
	m.ShowPATForm(existing.Provider, &existing)
	nextField(m)
	m.patInputs[patFieldToken].SetValue("rotated")

	account, err := m.PATAccount()
	if err != nil {
		t.Fatal(err)
	}
	if account.ID != "pat-1" || account.Token != "rotated" || account.Organization != "contoso" || !m.IsEditingExistingPAT() {
		t.Errorf("expected the edited account with its new token, got %+v", account)
	}
	if !strings.Contains(ansi.Strip(m.View()), "Edit work") {
		t.Error("expected the form titled with the edited account")
	}
}
