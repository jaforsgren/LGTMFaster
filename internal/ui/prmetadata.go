package ui

import (
	"fmt"
	"strconv"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/johanforsgren/lgtmfaster/internal/domain"
	"github.com/johanforsgren/lgtmfaster/internal/logger"
	"github.com/johanforsgren/lgtmfaster/internal/ui/views"
)

const (
	prMetadataStatusDelay = 4 * time.Second
	// clearPRColorKey after the colour prefix removes the colour; 1.. pick from domain.PRColors.
	clearPRColorKey = "0"
)

var colorShortHelp = fmt.Sprintf("%s1-%d", keyColorPrefix, len(domain.PRColors))

// applyPRMetadata hands the stored favorites and colours to the PR list and the dashboard.
func (m Model) applyPRMetadata() {
	favorites, err := m.repository.ListPRFavorites()
	if err != nil {
		logger.LogError("LOAD_PR_FAVORITES", "storage", err)
		return
	}
	colors, err := m.repository.ListPRColors()
	if err != nil {
		logger.LogError("LOAD_PR_COLORS", "storage", err)
		return
	}
	metadata := views.NewPRMetadata(favorites, colors)
	m.prListView.SetMetadata(metadata)
	m.dashboardView.SetMetadata(metadata)
}

func (m Model) togglePRFavorite() (Model, tea.Cmd) {
	pr := m.selectedPR()
	if pr == nil {
		m.statusBar.SetMessage(noPRSelectedMessage, true)
		return m, nil
	}

	isFavorite, err := m.repository.TogglePRFavorite(pr.Key())
	if err != nil {
		m.statusBar.SetMessage(fmt.Sprintf("Failed to update favorites: %v", err), true)
		return m, nil
	}

	m.applyPRMetadata()
	name := prName(*pr)
	if isFavorite {
		m.statusBar.SetMessage(fmt.Sprintf("Added %s to favorites", name), false)
	} else {
		m.statusBar.SetMessage(fmt.Sprintf("Removed %s from favorites", name), false)
	}
	return m, clearStatusAfterDelay(prMetadataStatusDelay)
}

func (m Model) togglePRFavoritesOnly() (Model, tea.Cmd) {
	m.prListView.ToggleFavoritesOnly()
	if m.prListView.IsFavoritesOnly() {
		m.statusBar.SetMessage("Showing favorite pull requests only", false)
	} else {
		m.statusBar.SetMessage("Showing all pull requests", false)
	}
	return m, clearStatusAfterDelay(prMetadataStatusDelay)
}

func prName(pr domain.PullRequest) string {
	return fmt.Sprintf("PR #%d", pr.Number)
}

// handleColorPrefixKey starts a colour motion; the next key picks the colour (c1..c6, c0 clears).
func handleColorPrefixKey(m Model) (Model, tea.Cmd) {
	m.pendingPrefix = keyColorPrefix
	return m, nil
}

// completeColor colours the selected pull request with the colour key picks and reports whether key
// picked one.
func (m Model) completeColor(key string) (Model, tea.Cmd, bool) {
	color, ok := prColorForKey(key)
	if !ok {
		return m, nil, false
	}
	m, cmd := m.setPRColor(color)
	return m, cmd, true
}

func prColorForKey(key string) (domain.PRColor, bool) {
	if key == clearPRColorKey {
		return domain.PRColorNone, true
	}
	number, err := strconv.Atoi(key)
	if err != nil || number < 1 || number > len(domain.PRColors) {
		return domain.PRColorNone, false
	}
	return domain.PRColors[number-1], true
}

func (m Model) setPRColor(color domain.PRColor) (Model, tea.Cmd) {
	pr := m.selectedPR()
	if pr == nil {
		m.statusBar.SetMessage(noPRSelectedMessage, true)
		return m, nil
	}

	if err := m.repository.SetPRColor(pr.Key(), color); err != nil {
		m.statusBar.SetMessage(fmt.Sprintf("Failed to update color: %v", err), true)
		return m, nil
	}

	m.applyPRMetadata()
	if color == domain.PRColorNone {
		m.statusBar.SetMessage(fmt.Sprintf("Removed the color of %s", prName(*pr)), false)
	} else {
		m.statusBar.SetMessage(fmt.Sprintf("Colored %s %s", prName(*pr), color), false)
	}
	return m, clearStatusAfterDelay(prMetadataStatusDelay)
}
