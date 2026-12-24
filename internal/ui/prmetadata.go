package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/logger"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
	"github.com/jaforsgren/LGTMFaster/internal/ui/theme"
	"github.com/jaforsgren/LGTMFaster/internal/ui/views"
)

// The colour chord: C, then a digit picks that preset from Settings.PRColors and 0 clears it.
var colorShortHelp = kit.ColorChordShortHelp(keyColorPrefix)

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
	metadata := views.NewPRMetadata(favorites, colors, m.prColorPalette())
	m.prListView.SetMetadata(metadata)
	m.dashboardView.SetMetadata(metadata)
	m.newsView.SetMetadata(metadata)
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
	return m, m.clearStatusLater()
}

func (m Model) togglePRFavoritesOnly() (Model, tea.Cmd) {
	m.prListView.ToggleFavoritesOnly()
	if m.prListView.IsFavoritesOnly() {
		m.statusBar.SetMessage("Showing favorite pull requests only", false)
	} else {
		m.statusBar.SetMessage("Showing all pull requests", false)
	}
	return m, m.clearStatusLater()
}

func prName(pr domain.PullRequest) string {
	return fmt.Sprintf("PR #%d", pr.Number)
}

// prColorPalette is the configured colour presets; the defaults when the settings can't be read.
func (m Model) prColorPalette() domain.PRColorPalette {
	settings, err := m.repository.GetSettings()
	if err != nil {
		logger.LogError("LOAD_PR_COLOR_PALETTE", "storage", err)
		return domain.DefaultPRColors
	}
	return settings.PRColors
}

// handleColorPrefixKey starts the colour chord and lists the presets in the status bar, so the
// chord's second key doesn't have to be memorised.
func handleColorPrefixKey(m Model) (Model, tea.Cmd) {
	if m.selectedPR() == nil {
		m.statusBar.SetMessage(noPRSelectedMessage, true)
		return m, nil
	}
	m.pendingPrefix = keyColorPrefix
	m.statusBar.SetMessage(kit.ColorChordPrompt(colorPresets(m.prColorPalette()), theme.ColorText), false)
	return m, nil
}

func colorPresets(palette domain.PRColorPalette) []kit.ColorPreset {
	presets := make([]kit.ColorPreset, len(palette))
	for i, color := range palette {
		presets[i] = kit.ColorPreset(color)
	}
	return presets
}

// completeColor ends the colour chord, colouring the selected pull request with the preset key
// picks, and reports whether key picked one; other keys then act as ordinary keys.
func (m Model) completeColor(key string) (Model, tea.Cmd, bool) {
	m.statusBar.ClearMessage()
	name, picked := kit.ParseColorChord(key, colorPresets(m.prColorPalette()))
	if !picked {
		return m, nil, false
	}
	m, cmd := m.setPRColor(name)
	return m, cmd, true
}

func (m Model) setPRColor(name string) (Model, tea.Cmd) {
	pr := m.selectedPR()
	if pr == nil {
		m.statusBar.SetMessage(noPRSelectedMessage, true)
		return m, nil
	}

	if err := m.repository.SetPRColor(pr.Key(), name); err != nil {
		m.statusBar.SetMessage(fmt.Sprintf("Failed to update color: %v", err), true)
		return m, nil
	}

	m.applyPRMetadata()
	if name == domain.NoPRColor {
		m.statusBar.SetMessage(fmt.Sprintf("Removed the color of %s", prName(*pr)), false)
	} else {
		m.statusBar.SetMessage(fmt.Sprintf("Colored %s %s", prName(*pr), name), false)
	}
	return m, m.clearStatusLater()
}
