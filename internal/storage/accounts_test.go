package storage

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/pat"
)

func newAccountsRepository(t *testing.T) *LocalRepository {
	t.Helper()
	t.Setenv(ConfigDirEnv, t.TempDir())
	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatal(err)
	}
	return repo
}

const (
	testPATID   = "pat-1"
	testOAuthID = "oauth-1"
	testToken   = "token-pat-1"
)

func patAccount() domain.Account {
	return domain.Account{ID: testPATID, Name: "PAT", Auth: domain.AuthMethodPAT, Provider: domain.ProviderGitHub, Token: testToken, Username: "user"}
}

func oauthTestAccount() domain.Account {
	return domain.Account{ID: testOAuthID, Name: "OAuth", Auth: domain.AuthMethodOAuth, Provider: domain.ProviderAzureDevOps, Username: "user", Organization: "org", TenantID: "tenant"}
}

func saveAccounts(t *testing.T, repo *LocalRepository, accounts ...domain.Account) {
	t.Helper()
	for _, account := range accounts {
		if err := repo.SaveAccount(account); err != nil {
			t.Fatal(err)
		}
	}
}

func accountByID(t *testing.T, repo *LocalRepository, id string) domain.Account {
	t.Helper()
	account, err := repo.GetAccount(id)
	if err != nil {
		t.Fatal(err)
	}
	return *account
}

func TestAccounts_PATTokensStayInPATsFileAndOAuthAccountsInConfig(t *testing.T) {
	repo := newAccountsRepository(t)
	saveAccounts(t, repo, patAccount(), oauthTestAccount())

	patsFile, err := os.ReadFile(filepath.Join(filepath.Dir(repo.ConfigPath()), pat.FileName))
	if err != nil {
		t.Fatal(err)
	}
	config, err := os.ReadFile(repo.ConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(patsFile), testToken) || strings.Contains(string(config), testToken) {
		t.Error("expected the PAT's token in pats.yaml only")
	}
	if !strings.Contains(string(config), testOAuthID) || strings.Contains(string(patsFile), testOAuthID) {
		t.Error("expected the OAuth account in config.json only")
	}
}

func TestAccounts_ListsPATsThenOAuthWithTheirKind(t *testing.T) {
	repo := newAccountsRepository(t)
	saveAccounts(t, repo, oauthTestAccount(), patAccount())

	accounts, err := repo.ListAccounts()
	if err != nil {
		t.Fatal(err)
	}
	if len(accounts) != 2 || accounts[0].Auth != domain.AuthMethodPAT || accounts[1].Auth != domain.AuthMethodOAuth {
		t.Fatalf("expected the PAT then the OAuth account, got %+v", accounts)
	}
	if accounts[1].TenantID != "tenant" || accounts[1].Token != "" {
		t.Errorf("expected the OAuth account's tenant and no token, got %+v", accounts[1])
	}
}

func TestAccounts_NewAccountIsSelectedAndTheFirstIsPrimary(t *testing.T) {
	repo := newAccountsRepository(t)
	saveAccounts(t, repo, oauthTestAccount(), patAccount())

	first, second := accountByID(t, repo, testOAuthID), accountByID(t, repo, testPATID)
	if !first.IsSelected || !first.IsPrimary {
		t.Errorf("expected the first account selected and primary, got %+v", first)
	}
	if !second.IsSelected || second.IsPrimary {
		t.Errorf("expected the second account selected but not primary, got %+v", second)
	}
}

func TestAccounts_UpdateKeepsTheSelection(t *testing.T) {
	repo := newAccountsRepository(t)
	saveAccounts(t, repo, patAccount(), oauthTestAccount())
	if err := repo.ToggleAccountSelection(testOAuthID); err != nil {
		t.Fatal(err)
	}

	renamed := oauthTestAccount()
	renamed.Name = "Renamed"
	updatedPAT := patAccount()
	updatedPAT.Token = "rotated"
	saveAccounts(t, repo, renamed, updatedPAT)

	if got := accountByID(t, repo, testOAuthID); got.Name != "Renamed" || got.IsSelected {
		t.Errorf("expected the renamed OAuth account to stay inactive, got %+v", got)
	}
	if got := accountByID(t, repo, testPATID); got.Token != "rotated" || !got.IsPrimary {
		t.Errorf("expected the PAT's new token and its primary role kept, got %+v", got)
	}
}

func TestAccounts_LastSelectedAccountOfEitherKindStaysSelected(t *testing.T) {
	repo := newAccountsRepository(t)
	saveAccounts(t, repo, patAccount(), oauthTestAccount())

	if err := repo.ToggleAccountSelection(testPATID); err != nil {
		t.Fatalf("expected the PAT to deactivate while the OAuth account is active: %v", err)
	}
	if err := repo.ToggleAccountSelection(testOAuthID); !errors.Is(err, ErrLastSelectedAccount) {
		t.Errorf("expected the last active account to stay active, got %v", err)
	}
}

func TestAccounts_DeactivatedPrimaryPassesToTheOtherKind(t *testing.T) {
	repo := newAccountsRepository(t)
	saveAccounts(t, repo, patAccount(), oauthTestAccount())

	if err := repo.ToggleAccountSelection(testPATID); err != nil {
		t.Fatal(err)
	}

	if !accountByID(t, repo, testOAuthID).IsPrimary || repo.pats.Primary != "" {
		t.Errorf("expected the OAuth account to become the one primary, pats.yaml primary %q", repo.pats.Primary)
	}
}

func TestAccounts_SetPrimaryKeepsOnePrimaryAcrossBothFiles(t *testing.T) {
	repo := newAccountsRepository(t)
	saveAccounts(t, repo, patAccount(), oauthTestAccount())

	if err := repo.SetPrimaryAccount(testOAuthID); err != nil {
		t.Fatal(err)
	}
	if repo.pats.Primary != "" || repo.config.PrimaryOAuthAccount != testOAuthID {
		t.Errorf("expected only config.json to name the primary, got pats %q config %q", repo.pats.Primary, repo.config.PrimaryOAuthAccount)
	}

	if err := repo.SetPrimaryAccount(testPATID); err != nil {
		t.Fatal(err)
	}
	if repo.pats.Primary != testPATID || repo.config.PrimaryOAuthAccount != "" {
		t.Errorf("expected only pats.yaml to name the primary, got pats %q config %q", repo.pats.Primary, repo.config.PrimaryOAuthAccount)
	}
}

func TestAccounts_PrimaryMustBeSelected(t *testing.T) {
	repo := newAccountsRepository(t)
	saveAccounts(t, repo, patAccount(), oauthTestAccount())
	if err := repo.ToggleAccountSelection(testOAuthID); err != nil {
		t.Fatal(err)
	}

	if err := repo.SetPrimaryAccount(testOAuthID); !errors.Is(err, ErrPrimaryNotSelected) {
		t.Errorf("expected an inactive account to be refused as primary, got %v", err)
	}
}

func TestAccounts_DeletingThePrimaryPassesItOn(t *testing.T) {
	for _, kind := range []struct {
		name    string
		primary domain.Account
		other   domain.Account
	}{
		{"PAT", patAccount(), oauthTestAccount()},
		{"OAuth", oauthTestAccount(), patAccount()},
	} {
		t.Run(kind.name, func(t *testing.T) {
			repo := newAccountsRepository(t)
			saveAccounts(t, repo, kind.primary, kind.other)

			if err := repo.DeleteAccount(kind.primary.ID); err != nil {
				t.Fatal(err)
			}

			if _, err := repo.GetAccount(kind.primary.ID); !errors.As(err, new(*AccountNotFoundError)) {
				t.Errorf("expected the deleted account gone, got %v", err)
			}
			if !accountByID(t, repo, kind.other.ID).IsPrimary {
				t.Error("expected the remaining account to become primary")
			}
		})
	}
}

func TestAccounts_SaveRequiresAnID(t *testing.T) {
	repo := newAccountsRepository(t)

	if err := repo.SaveAccount(domain.Account{Name: "nameless", Auth: domain.AuthMethodOAuth}); !errors.Is(err, ErrAccountIDMissing) {
		t.Errorf("expected an account without an ID to be refused, got %v", err)
	}
}

func TestAccounts_ActivePATWithNothingSelectedIsSelected(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(ConfigDirEnv, dir)
	patsFile := "pats:\n  - id: pat-1\n    name: Old\n    token: secret\n    provider: github\nactive: pat-1\n"
	if err := os.WriteFile(filepath.Join(dir, pat.FileName), []byte(patsFile), pat.StoreFilePerms); err != nil {
		t.Fatal(err)
	}

	repo, err := NewLocalRepository()
	if err != nil {
		t.Fatal(err)
	}

	if got := accountByID(t, repo, testPATID); !got.IsSelected || !got.IsPrimary {
		t.Errorf("expected the active PAT selected and primary, got %+v", got)
	}
}
