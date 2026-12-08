package views

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

var prColorForegrounds = map[domain.PRColor]lipgloss.Color{
	domain.PRColorRed:    lipgloss.Color("#EF4444"),
	domain.PRColorOrange: lipgloss.Color("#F97316"),
	domain.PRColorYellow: lipgloss.Color("#FACC15"),
	domain.PRColorGreen:  lipgloss.Color("#22C55E"),
	domain.PRColorBlue:   lipgloss.Color("#3B82F6"),
	domain.PRColorPurple: lipgloss.Color("#A855F7"),
}

// PRMetadata is what the user keeps locally about pull requests, keyed by PullRequest.Key.
type PRMetadata struct {
	favorites map[string]bool
	colors    map[string]domain.PRColor
}

func NewPRMetadata(favoriteKeys []string, colors map[string]domain.PRColor) PRMetadata {
	favorites := make(map[string]bool, len(favoriteKeys))
	for _, key := range favoriteKeys {
		favorites[key] = true
	}
	return PRMetadata{favorites: favorites, colors: colors}
}

func (d PRMetadata) IsFavorite(pr domain.PullRequest) bool {
	return d.favorites[pr.Key()]
}

func (d PRMetadata) ColorOf(pr domain.PullRequest) domain.PRColor {
	return d.colors[pr.Key()]
}

// prMarks is how a pull request's row is marked: the markers in front of its title and its colour.
type prMarks struct {
	clone    cloneState
	favorite bool
	color    domain.PRColor
}

func newPRMarks(pr domain.PullRequest, links RepositoryLinks, metadata PRMetadata) prMarks {
	return prMarks{clone: links.stateOf(pr), favorite: metadata.IsFavorite(pr), color: metadata.ColorOf(pr)}
}

// withColor colours the whole row, selected or not, in the pull request's colour; an unknown colour
// from a hand-edited config leaves it as it is.
func (r listRow) withColor(color domain.PRColor) listRow {
	if foreground, ok := prColorForegrounds[color]; ok {
		r.accent = foreground
	}
	return r
}
