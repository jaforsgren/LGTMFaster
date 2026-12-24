package domain

import (
	"fmt"
	"net/url"
	"strings"
)

const (
	githubPullRequestURLFormat      = "https://github.com/%s/pull/%d"
	azureDevOpsPullRequestURLFormat = "https://dev.azure.com/%s/%s/_git/%s/pullrequest/%d"
	repositoryFullNameSeparator     = "/"
)

// GitRemote is the repository a local clone's remote points at.
type GitRemote struct {
	Provider ProviderType
	// Organization is the Azure DevOps organization; empty for GitHub.
	Organization string
	// RepositoryFullName is "owner/repo" on GitHub and "project/repo" on Azure DevOps, as in
	// PR identifiers.
	RepositoryFullName string
}

// PullRequestURL is the web address of the remote's pull request with the given number.
func (r GitRemote) PullRequestURL(number int) string {
	if r.Provider == ProviderGitHub {
		return fmt.Sprintf(githubPullRequestURLFormat, r.RepositoryFullName, number)
	}
	project, repository, _ := strings.Cut(r.RepositoryFullName, repositoryFullNameSeparator)
	return fmt.Sprintf(azureDevOpsPullRequestURLFormat,
		url.PathEscape(r.Organization), url.PathEscape(project), url.PathEscape(repository), number)
}

// MatchAccount picks the account that can reach the remote: of its provider and, on Azure DevOps, its
// organization; the primary one first, then a selected one.
func MatchAccount(accounts []Account, remote GitRemote) (Account, error) {
	var match *Account
	for i, account := range accounts {
		if !account.canReach(remote) {
			continue
		}
		if match == nil || account.rank() > match.rank() {
			match = &accounts[i]
		}
	}
	if match == nil {
		if remote.Provider == ProviderAzureDevOps {
			return Account{}, fmt.Errorf("no Azure DevOps account for organization %s", remote.Organization)
		}
		return Account{}, fmt.Errorf("no %s account", remote.Provider)
	}
	return *match, nil
}

// SelectedAccounts are the accounts the TUI works with.
func SelectedAccounts(accounts []Account) []Account {
	var selected []Account
	for _, account := range accounts {
		if account.IsSelected {
			selected = append(selected, account)
		}
	}
	return selected
}

func (a Account) canReach(remote GitRemote) bool {
	if a.Provider != remote.Provider {
		return false
	}
	return remote.Provider != ProviderAzureDevOps || strings.EqualFold(a.Organization, remote.Organization)
}

// Account ranks for MatchAccount: a higher one is preferred.
const (
	accountRankOther = iota
	accountRankSelected
	accountRankPrimary
)

func (a Account) rank() int {
	switch {
	case a.IsPrimary:
		return accountRankPrimary
	case a.IsSelected:
		return accountRankSelected
	}
	return accountRankOther
}
