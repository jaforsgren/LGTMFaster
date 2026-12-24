package cli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jaforsgren/LGTMFaster/internal/auth"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/signin"
	"github.com/jaforsgren/LGTMFaster/internal/signin/signintest"
)

const cancelWait = time.Second

type memoryRepository struct {
	accounts []domain.Account
	settings domain.Settings
}

func (r *memoryRepository) ListAccounts() ([]domain.Account, error) { return r.accounts, nil }

func (r *memoryRepository) SaveAccount(account domain.Account) error {
	r.accounts = append(r.accounts, account)
	return nil
}

func (r *memoryRepository) GetSettings() (domain.Settings, error) { return r.settings, nil }

func (r *memoryRepository) SaveSettings(settings domain.Settings) error {
	r.settings = settings
	return nil
}

type staticOrganizations struct {
	organizations []string
	err           error
}

func (o staticOrganizations) ListOrganizations(context.Context, *http.Client) ([]string, error) {
	return o.organizations, o.err
}

type loginFixture struct {
	authenticator *signintest.Authenticator
	repository    *memoryRepository
	out           *bytes.Buffer
}

func newLoginFixture() loginFixture {
	return loginFixture{authenticator: signintest.NewAuthenticator(), repository: &memoryRepository{}, out: &bytes.Buffer{}}
}

func (f loginFixture) login(input io.Reader, organizations ...string) Login {
	return Login{
		Authenticator: f.authenticator,
		Repository:    f.repository,
		Organizations: staticOrganizations{organizations: organizations},
		In:            input,
		Out:           f.out,
	}
}

func organizationNames(accounts []domain.Account) []string {
	names := make([]string, 0, len(accounts))
	for _, account := range accounts {
		names = append(names, account.Organization)
	}
	return names
}

func TestLoginRun_PrintsTheCodeAndTheVerificationLink(t *testing.T) {
	f := newLoginFixture()

	if err := f.login(strings.NewReader("")).Run(context.Background(), LoginRequest{Provider: domain.ProviderGitHub}); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	output := f.out.String()
	if !strings.Contains(output, signintest.VerificationURL) || !strings.Contains(output, signintest.UserCode) {
		t.Errorf("Expected the link and the code in the output, got:\n%s", output)
	}
}

func TestLoginRun_GitHubSavesOneAccount(t *testing.T) {
	f := newLoginFixture()

	if err := f.login(strings.NewReader("")).Run(context.Background(), LoginRequest{Provider: domain.ProviderGitHub}); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	accounts := f.repository.accounts
	if len(accounts) != 1 || accounts[0].Provider != domain.ProviderGitHub || accounts[0].Username != signintest.Username {
		t.Fatalf("Expected one GitHub account, got %+v", accounts)
	}
	if !f.authenticator.HasCredentials(accounts[0].ID) || !strings.Contains(f.out.String(), "Added account "+signintest.Username) {
		t.Errorf("Expected stored credentials and a summary, got:\n%s", f.out.String())
	}
}

func TestLoginRun_AzureDevOpsAddsTheChosenOrganizations(t *testing.T) {
	f := newLoginFixture()

	err := f.login(strings.NewReader("3,1\n"), "contoso", "fabrikam", "northwind").Run(context.Background(), LoginRequest{Provider: domain.ProviderAzureDevOps})

	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if got := strings.Join(organizationNames(f.repository.accounts), ","); got != "northwind,contoso" {
		t.Errorf("Expected northwind and contoso, got %s", got)
	}
	for _, account := range f.repository.accounts {
		if account.TenantID != signintest.TenantID || !f.authenticator.HasCredentials(account.ID) {
			t.Errorf("Expected credentials and the tenant on %+v", account)
		}
	}
}

func TestLoginRun_AzureDevOpsEmptyAnswerAddsEveryOrganization(t *testing.T) {
	f := newLoginFixture()

	if err := f.login(strings.NewReader("\n"), "contoso", "fabrikam").Run(context.Background(), LoginRequest{Provider: domain.ProviderAzureDevOps}); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	if got := strings.Join(organizationNames(f.repository.accounts), ","); got != "contoso,fabrikam" {
		t.Errorf("Expected every organization, got %s", got)
	}
}

func TestLoginRun_AzureDevOpsAsksAgainAfterAnInvalidChoice(t *testing.T) {
	f := newLoginFixture()

	if err := f.login(strings.NewReader("7\n2\n"), "contoso", "fabrikam").Run(context.Background(), LoginRequest{Provider: domain.ProviderAzureDevOps}); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	if got := strings.Join(organizationNames(f.repository.accounts), ","); got != "fabrikam" {
		t.Errorf("Expected fabrikam, got %s", got)
	}
	if !strings.Contains(f.out.String(), ErrInvalidOrganizationChoice.Error()) {
		t.Errorf("Expected the invalid choice reported, got:\n%s", f.out.String())
	}
}

func TestLoginRun_AzureDevOpsWithoutListedOrganizationsAsksForTheName(t *testing.T) {
	f := newLoginFixture()

	if err := f.login(strings.NewReader("\n  contoso \n")).Run(context.Background(), LoginRequest{Provider: domain.ProviderAzureDevOps}); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	if got := strings.Join(organizationNames(f.repository.accounts), ","); got != "contoso" {
		t.Errorf("Expected the typed organization, got %s", got)
	}
}

func TestLoginRun_AzureDevOpsWithoutAnOrganizationDiscardsTheSignIn(t *testing.T) {
	f := newLoginFixture()

	err := f.login(strings.NewReader("")).Run(context.Background(), LoginRequest{Provider: domain.ProviderAzureDevOps})

	if !errors.Is(err, signin.ErrNoOrganization) {
		t.Errorf("Expected ErrNoOrganization, got %v", err)
	}
	if f.authenticator.CredentialCount() != 0 || len(f.repository.accounts) != 0 {
		t.Error("Expected the credentials discarded and no account saved")
	}
}

func TestLoginRun_CancellingThePromptDiscardsTheSignIn(t *testing.T) {
	f := newLoginFixture()
	input, _ := io.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	go func() {
		done <- f.login(input, "contoso").Run(ctx, LoginRequest{Provider: domain.ProviderAzureDevOps})
	}()
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Expected the cancellation, got %v", err)
		}
	case <-time.After(cancelWait):
		t.Fatal("Expected the prompt to end on cancellation")
	}
	if f.authenticator.CredentialCount() != 0 {
		t.Error("Expected the credentials discarded")
	}
}

func TestLoginRun_TheSameUserAgainSignsTheConfiguredAccountIn(t *testing.T) {
	f := newLoginFixture()
	existing := domain.Account{ID: "existing", Name: "octocat", Auth: domain.AuthMethodOAuth, Provider: domain.ProviderGitHub, Username: signintest.Username}
	f.repository.accounts = []domain.Account{existing}

	if err := f.login(strings.NewReader("")).Run(context.Background(), LoginRequest{Provider: domain.ProviderGitHub}); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	if len(f.repository.accounts) != 1 || !f.authenticator.HasCredentials(existing.ID) || f.authenticator.CredentialCount() != 1 {
		t.Errorf("Expected the existing account to take over the credentials, got %+v", f.repository.accounts)
	}
	if !strings.Contains(f.out.String(), "Signed account octocat in again") {
		t.Errorf("Expected the existing account named, got:\n%s", f.out.String())
	}
}

func TestLoginRun_SavesAClientIDGivenOnTheCommandLine(t *testing.T) {
	f := newLoginFixture()

	if err := f.login(strings.NewReader("")).Run(context.Background(), LoginRequest{Provider: domain.ProviderGitHub, ClientID: "flag-client"}); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	if f.repository.settings.GitHubClientID != "flag-client" {
		t.Errorf("Expected the client ID saved, got %+v", f.repository.settings)
	}
}

func TestLoginRun_KeepsTheSettingsWithoutAClientID(t *testing.T) {
	f := newLoginFixture()
	f.repository.settings = domain.Settings{GitHubClientID: "configured"}

	if err := f.login(strings.NewReader("")).Run(context.Background(), LoginRequest{Provider: domain.ProviderGitHub}); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	if f.repository.settings.GitHubClientID != "configured" {
		t.Errorf("Expected the settings untouched, got %+v", f.repository.settings)
	}
}

func TestLoginRun_ReportsADeniedSignInWithoutSavingAnything(t *testing.T) {
	f := newLoginFixture()
	f.authenticator.SetLoginErr(auth.ErrLoginDenied)

	err := f.login(strings.NewReader("")).Run(context.Background(), LoginRequest{Provider: domain.ProviderGitHub, ClientID: "flag-client"})

	if !errors.Is(err, auth.ErrLoginDenied) {
		t.Errorf("Expected ErrLoginDenied, got %v", err)
	}
	if len(f.repository.accounts) != 0 || f.repository.settings.GitHubClientID != "" {
		t.Error("Expected nothing saved")
	}
}

func TestParseOrganizationChoice_DropsRepeatedNumbers(t *testing.T) {
	chosen, err := parseOrganizationChoice(" 2, 2 ,1", []string{"contoso", "fabrikam"})

	if err != nil || strings.Join(chosen, ",") != "fabrikam,contoso" {
		t.Errorf("Expected fabrikam,contoso, got %v, %v", chosen, err)
	}
}

func TestParseOrganizationChoice_RejectsWhatIsNotAListedNumber(t *testing.T) {
	for _, answer := range []string{"0", "3", "contoso", "1,,2"} {
		if _, err := parseOrganizationChoice(answer, []string{"contoso", "fabrikam"}); !errors.Is(err, ErrInvalidOrganizationChoice) {
			t.Errorf("parseOrganizationChoice(%q): expected ErrInvalidOrganizationChoice, got %v", answer, err)
		}
	}
}
