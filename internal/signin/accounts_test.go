package signin

import (
	"errors"
	"testing"

	"github.com/jaforsgren/LGTMFaster/internal/auth"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/signin/signintest"
)

const signInAccountID = "sign-in"

var identity = auth.Identity{Username: "octocat", TenantID: "tenant-1"}

type recordingSaver struct {
	saved []domain.Account
	err   error
}

func (s *recordingSaver) SaveAccount(account domain.Account) error {
	if s.err != nil {
		return s.err
	}
	s.saved = append(s.saved, account)
	return nil
}

func TestParseProvider_AcceptsAliasesInAnyCase(t *testing.T) {
	cases := map[string]domain.ProviderType{
		"github": domain.ProviderGitHub, "GH": domain.ProviderGitHub,
		"azure": domain.ProviderAzureDevOps, "AzureDevOps": domain.ProviderAzureDevOps, "ado": domain.ProviderAzureDevOps,
	}
	for name, want := range cases {
		if got, err := ParseProvider(name); err != nil || got != want {
			t.Errorf("ParseProvider(%q) = %q, %v; want %q", name, got, err, want)
		}
	}
}

func TestParseProvider_RejectsUnknownProviders(t *testing.T) {
	if _, err := ParseProvider("gitlab"); !errors.Is(err, ErrUnknownProvider) {
		t.Errorf("Expected ErrUnknownProvider, got %v", err)
	}
}

func TestNewAccounts_GitHubCreatesOneAccountNamedAfterTheUser(t *testing.T) {
	accounts, err := NewAccounts(signintest.NewAuthenticator(), nil, domain.ProviderGitHub, signInAccountID, identity, nil)

	if err != nil {
		t.Fatalf("NewAccounts failed: %v", err)
	}
	want := domain.Account{ID: signInAccountID, Name: "octocat", Auth: domain.AuthMethodOAuth, Provider: domain.ProviderGitHub, Username: "octocat"}
	if len(accounts) != 1 || accounts[0] != want {
		t.Errorf("Expected %+v, got %+v", want, accounts)
	}
}

func TestNewAccounts_AzureDevOpsCreatesAnAccountPerOrganizationWithItsOwnCredentials(t *testing.T) {
	authenticator := signintest.NewAuthenticator()
	authenticator.Store(signInAccountID)

	accounts, err := NewAccounts(authenticator, nil, domain.ProviderAzureDevOps, signInAccountID, identity, []string{"contoso", "fabrikam"})

	if err != nil {
		t.Fatalf("NewAccounts failed: %v", err)
	}
	if len(accounts) != 2 || accounts[0].ID != signInAccountID || accounts[1].ID == signInAccountID {
		t.Fatalf("Expected the first organization to keep the sign-in's ID, got %+v", accounts)
	}
	for _, account := range accounts {
		if account.TenantID != identity.TenantID || account.Name != account.Organization || !authenticator.HasCredentials(account.ID) {
			t.Errorf("Expected a named account with credentials and the tenant, got %+v", account)
		}
	}
}

func TestNewAccounts_AzureDevOpsNeedsAnOrganization(t *testing.T) {
	_, err := NewAccounts(signintest.NewAuthenticator(), nil, domain.ProviderAzureDevOps, signInAccountID, identity, nil)

	if !errors.Is(err, ErrNoOrganization) {
		t.Errorf("Expected ErrNoOrganization, got %v", err)
	}
}

func TestNewAccounts_AddsTheUserNameWhenTheNameIsTaken(t *testing.T) {
	configured := []domain.Account{{ID: "other", Name: "contoso"}}
	authenticator := signintest.NewAuthenticator()
	authenticator.Store(signInAccountID)

	accounts, err := NewAccounts(authenticator, configured, domain.ProviderAzureDevOps, signInAccountID, identity, []string{"contoso"})

	if err != nil || accounts[0].Name != "contoso (octocat)" {
		t.Errorf("Expected a unique name, got %+v, %v", accounts, err)
	}
}

func TestSaveAccounts_StoresNewAccounts(t *testing.T) {
	saver := &recordingSaver{}
	accounts := []domain.Account{{ID: signInAccountID, Provider: domain.ProviderGitHub, Username: "octocat"}}

	takenOver, err := SaveAccounts(saver, signintest.NewAuthenticator(), nil, accounts)

	if err != nil || len(takenOver) != 0 || len(saver.saved) != 1 {
		t.Errorf("Expected the account saved, got saved=%+v takenOver=%v err=%v", saver.saved, takenOver, err)
	}
}

func TestSaveAccounts_TheSameUserAgainMovesTheCredentialsToTheConfiguredAccount(t *testing.T) {
	saver := &recordingSaver{}
	authenticator := signintest.NewAuthenticator()
	authenticator.Store(signInAccountID)
	configured := []domain.Account{{ID: "existing", Auth: domain.AuthMethodOAuth, Provider: domain.ProviderGitHub, Username: "OctoCat"}}
	accounts := []domain.Account{{ID: signInAccountID, Provider: domain.ProviderGitHub, Username: "octocat"}}

	takenOver, err := SaveAccounts(saver, authenticator, configured, accounts)

	if err != nil || len(takenOver) != 1 || takenOver[0] != "existing" {
		t.Fatalf("Expected the existing account to take over, got %v, %v", takenOver, err)
	}
	if len(saver.saved) != 0 || !authenticator.HasCredentials("existing") || authenticator.HasCredentials(signInAccountID) {
		t.Error("Expected the credentials moved and no duplicate account saved")
	}
}

func TestSaveAccounts_ReportsSaveFailures(t *testing.T) {
	saveErr := errors.New("disk full")
	accounts := []domain.Account{{ID: signInAccountID, Provider: domain.ProviderGitHub}}

	if _, err := SaveAccounts(&recordingSaver{err: saveErr}, signintest.NewAuthenticator(), nil, accounts); !errors.Is(err, saveErr) {
		t.Errorf("Expected the save error, got %v", err)
	}
}

func TestFindMatchingAccount_NeedsTheSameProviderAndOrganization(t *testing.T) {
	configured := []domain.Account{
		{ID: "github", Auth: domain.AuthMethodOAuth, Provider: domain.ProviderGitHub, Username: "octocat"},
		{ID: "contoso", Auth: domain.AuthMethodOAuth, Provider: domain.ProviderAzureDevOps, Username: "octocat", Organization: "contoso"},
	}

	match := FindMatchingAccount(configured, domain.Account{Provider: domain.ProviderAzureDevOps, Username: "octocat", Organization: "contoso"})
	other := FindMatchingAccount(configured, domain.Account{Provider: domain.ProviderAzureDevOps, Username: "octocat", Organization: "fabrikam"})

	if match == nil || match.ID != "contoso" || other != nil {
		t.Errorf("Expected only the contoso account to match, got %+v and %+v", match, other)
	}
}

func TestFindMatchingAccount_NeverTakesOverAPAT(t *testing.T) {
	configured := []domain.Account{{ID: "pat", Auth: domain.AuthMethodPAT, Provider: domain.ProviderGitHub, Username: "octocat", Token: "ghp_secret"}}

	if match := FindMatchingAccount(configured, domain.Account{Provider: domain.ProviderGitHub, Username: "octocat"}); match != nil {
		t.Errorf("Expected a PAT account for the same user to stay apart, got %+v", match)
	}
}
