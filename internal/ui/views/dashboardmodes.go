package views

import (
	"strings"
)

const (
	dashboardModesTitle      = "Modes"
	dashboardModesInnerWidth = 46
	// dashboardModesMinWidth is the narrowest dashboard that still shows the Modes pane; below it
	// the pull request columns need the room.
	dashboardModesMinWidth = 190
	modeNameWidth          = 15
	modeKeysWidth          = 4
	modeColumnGap          = " "
)

// DashboardMode is a view the dashboard's Modes pane tells how to open: the keys (empty when
// only the command opens it) and the command with its aliases.
type DashboardMode struct {
	Name     string
	Keys     string
	Commands string
}

func (m *DashboardViewModel) SetModes(modes []DashboardMode) {
	m.modes = modes
}

func (m *DashboardViewModel) showsModes() bool {
	return len(m.modes) > 0 && m.width >= dashboardModesMinWidth
}

// modesOuterWidth is the width the Modes pane takes from the pull request columns.
func (m *DashboardViewModel) modesOuterWidth() int {
	if !m.showsModes() {
		return 0
	}
	return outerSize(dashboardModesInnerWidth, paneHorizontalPadding)
}

// modesNeededOuter is the grid height that shows every mode, 0 when the pane is hidden.
func (m *DashboardViewModel) modesNeededOuter() int {
	if !m.showsModes() {
		return 0
	}
	return outerSize(listTitleRows+len(m.modes), paneVerticalPadding)
}

func (m *DashboardViewModel) renderModes(gridHeight int) string {
	var b strings.Builder
	b.WriteString(listTitleStyle.Render(dashboardModesTitle))
	b.WriteString("\n\n")
	rows := make([]string, len(m.modes))
	for i, mode := range m.modes {
		rows[i] = detailValueStyle.Render(padToWidth(truncateString(mode.Name, modeNameWidth), modeNameWidth)) + modeColumnGap +
			detailLabelStyle.Render(padToWidth(mode.Keys, modeKeysWidth)) + modeColumnGap +
			listMutedStyle.Render(mode.Commands)
	}
	b.WriteString(strings.Join(rows, "\n"))
	return renderPane(b.String(), dashboardModesInnerWidth, innerSize(gridHeight, paneVerticalPadding), mainWindowBorderColor)
}
