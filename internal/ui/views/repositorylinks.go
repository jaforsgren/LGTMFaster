package views

import (
	"fmt"
	"strings"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

// cloneState is how far a pull request is available locally.
type cloneState int

const (
	cloneNone cloneState = iota
	// cloneLinked: its repository is linked to a clone, so its branch can be checked out.
	cloneLinked
	// cloneCheckedOut: its source branch is the one checked out in that clone.
	cloneCheckedOut
)

// cloneTitlePrefixes mark the clone state in front of a pull request's title.
var cloneTitlePrefixes = map[cloneState]string{
	cloneLinked:     "⌂ ",
	cloneCheckedOut: "⎇ ",
}

const (
	checkedOutSuffix    = " (checked out)"
	onOtherBranchFormat = " (on %s)"
)

// RepositoryLinks maps a repository's full name to the local clone it is linked to, and knows
// which branch each clone has checked out. Names are compared case-insensitively: a link made
// from a clone's remote may differ in case from the name the provider gives the repository.
type RepositoryLinks struct {
	byName map[string]domain.RepositoryLink
	// checkedOut maps a clone's path to its checked out branch, as last read.
	checkedOut map[string]string
}

func NewRepositoryLinks(links []domain.RepositoryLink, checkedOut map[string]string) RepositoryLinks {
	byName := make(map[string]domain.RepositoryLink, len(links))
	for _, link := range links {
		byName[strings.ToLower(link.RepoFullName)] = link
	}
	return RepositoryLinks{byName: byName, checkedOut: checkedOut}
}

// For is the link of the pull request's repository.
func (l RepositoryLinks) For(pr *domain.PullRequest) (domain.RepositoryLink, bool) {
	if pr == nil {
		return domain.RepositoryLink{}, false
	}
	link, ok := l.byName[strings.ToLower(pr.Repository.FullName)]
	return link, ok
}

// CheckedOutBranch is the branch last read as checked out in the clone, if it was read.
func (l RepositoryLinks) CheckedOutBranch(link domain.RepositoryLink) (string, bool) {
	branch, ok := l.checkedOut[link.LocalPath]
	return branch, ok
}

// IsCheckedOut reports whether the pull request's source branch is checked out in its clone.
func (l RepositoryLinks) IsCheckedOut(pr *domain.PullRequest) bool {
	link, ok := l.For(pr)
	if !ok {
		return false
	}
	branch, read := l.CheckedOutBranch(link)
	return read && pr.SourceBranch != "" && branch == pr.SourceBranch
}

func (l RepositoryLinks) stateOf(pr domain.PullRequest) cloneState {
	switch {
	case l.IsCheckedOut(&pr):
		return cloneCheckedOut
	case l.isLinked(pr):
		return cloneLinked
	}
	return cloneNone
}

func (l RepositoryLinks) isLinked(pr domain.PullRequest) bool {
	_, ok := l.For(&pr)
	return ok
}

// localDetail is the clone's path for the Info pane, with whether the pull request's branch is
// checked out there or which branch is.
func (l RepositoryLinks) localDetail(pr domain.PullRequest) (string, bool) {
	link, ok := l.For(&pr)
	if !ok {
		return "", false
	}
	branch, read := l.CheckedOutBranch(link)
	switch {
	case l.IsCheckedOut(&pr):
		return link.LocalPath + checkedOutSuffix, true
	case read:
		return link.LocalPath + fmt.Sprintf(onOtherBranchFormat, branch), true
	}
	return link.LocalPath, true
}
