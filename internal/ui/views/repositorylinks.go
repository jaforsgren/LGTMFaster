package views

import (
	"strings"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

// linkedRepoTitlePrefix marks a pull request whose repository is linked to a local clone, so its
// branch can be checked out from the list.
const linkedRepoTitlePrefix = "⌂ "

// RepositoryLinks maps a repository's full name to the local clone it is linked to. Names are
// compared case-insensitively: a link made from a clone's remote may differ in case from the
// name the provider gives the pull request's repository.
type RepositoryLinks map[string]domain.RepositoryLink

func NewRepositoryLinks(links []domain.RepositoryLink) RepositoryLinks {
	byName := make(RepositoryLinks, len(links))
	for _, link := range links {
		byName[strings.ToLower(link.RepoFullName)] = link
	}
	return byName
}

// For is the link of the pull request's repository.
func (l RepositoryLinks) For(pr *domain.PullRequest) (domain.RepositoryLink, bool) {
	if pr == nil {
		return domain.RepositoryLink{}, false
	}
	link, ok := l[strings.ToLower(pr.Repository.FullName)]
	return link, ok
}

func (l RepositoryLinks) isLinked(pr domain.PullRequest) bool {
	_, ok := l.For(&pr)
	return ok
}
