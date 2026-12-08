package views

import "github.com/johanforsgren/lgtmfaster/internal/domain"

// PRFavorites is the set of favorite pull requests, keyed by PullRequest.Key.
type PRFavorites map[string]bool

func NewPRFavorites(keys []string) PRFavorites {
	favorites := make(PRFavorites, len(keys))
	for _, key := range keys {
		favorites[key] = true
	}
	return favorites
}

func (f PRFavorites) Has(pr domain.PullRequest) bool {
	return f[pr.Key()]
}

// prMarks are the markers shown in front of a pull request's title.
type prMarks struct {
	clone    cloneState
	favorite bool
}

func newPRMarks(pr domain.PullRequest, links RepositoryLinks, favorites PRFavorites) prMarks {
	return prMarks{clone: links.stateOf(pr), favorite: favorites.Has(pr)}
}
