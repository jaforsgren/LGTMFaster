package views

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

func TestLoginView_WelcomeOffersBothProvidersAndQuit(t *testing.T) {
	m := NewLoginView()
	m.ShowProviders(true, false, "")

	view := ansi.Strip(m.View())
	for _, expected := range []string{loginWelcomeText, "Login with GitHub", "Login with Azure DevOps", "Quit"} {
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
