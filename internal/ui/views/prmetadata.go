package views

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

// PRMetadata is what the user keeps locally about pull requests, keyed by PullRequest.Key.
type PRMetadata struct {
	favorites map[string]bool
	colors    map[string]string
	palette   domain.PRColorPalette
}

func NewPRMetadata(favoriteKeys []string, colors map[string]string, palette domain.PRColorPalette) PRMetadata {
	favorites := make(map[string]bool, len(favoriteKeys))
	for _, key := range favoriteKeys {
		favorites[key] = true
	}
	return PRMetadata{favorites: favorites, colors: colors, palette: palette}
}

func (d PRMetadata) IsFavorite(pr domain.PullRequest) bool {
	return d.favorites[pr.Key()]
}

func (d PRMetadata) colorSortIndex(pr domain.PullRequest) int {
	return d.palette.SortIndex(d.colors[pr.Key()])
}

// accentOf is the pull request's colour; none for an uncoloured pull request or one naming a preset
// no longer in the config.
func (d PRMetadata) accentOf(pr domain.PullRequest) lipgloss.TerminalColor {
	preset, ok := d.palette.ByName(d.colors[pr.Key()])
	if !ok {
		return nil
	}
	return lipgloss.Color(preset.Color)
}

// prMarks is how a pull request's row is marked: the markers in front of its title and its colour.
type prMarks struct {
	clone    cloneState
	favorite bool
	accent   lipgloss.TerminalColor
}

func newPRMarks(pr domain.PullRequest, links RepositoryLinks, metadata PRMetadata) prMarks {
	return prMarks{clone: links.stateOf(pr), favorite: metadata.IsFavorite(pr), accent: metadata.accentOf(pr)}
}

// withAccent colours the whole row, selected or not, in the pull request's colour; no accent leaves
// it as it is.
func (r listRow) withAccent(accent lipgloss.TerminalColor) listRow {
	if accent != nil {
		r.accent = accent
	}
	return r
}
