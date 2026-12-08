package ui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/johanforsgren/lgtmfaster/internal/logger"
	"github.com/johanforsgren/lgtmfaster/internal/ui/views"
)

const prFavoriteStatusDelay = 4 * time.Second

func (m Model) applyPRFavorites() {
	keys, err := m.repository.ListPRFavorites()
	if err != nil {
		logger.LogError("LOAD_PR_FAVORITES", "storage", err)
		return
	}
	favorites := views.NewPRFavorites(keys)
	m.prListView.SetFavorites(favorites)
	m.dashboardView.SetFavorites(favorites)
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

	m.applyPRFavorites()
	name := fmt.Sprintf("PR #%d", pr.Number)
	if isFavorite {
		m.statusBar.SetMessage(fmt.Sprintf("Added %s to favorites", name), false)
	} else {
		m.statusBar.SetMessage(fmt.Sprintf("Removed %s from favorites", name), false)
	}
	return m, clearStatusAfterDelay(prFavoriteStatusDelay)
}

func (m Model) togglePRFavoritesOnly() (Model, tea.Cmd) {
	m.prListView.ToggleFavoritesOnly()
	if m.prListView.IsFavoritesOnly() {
		m.statusBar.SetMessage("Showing favorite pull requests only", false)
	} else {
		m.statusBar.SetMessage("Showing all pull requests", false)
	}
	return m, clearStatusAfterDelay(prFavoriteStatusDelay)
}
