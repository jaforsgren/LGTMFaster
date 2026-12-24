package ui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
	"github.com/jaforsgren/LGTMFaster/internal/ui/theme"
)

var (
	spinnerStyle = lipgloss.NewStyle().Foreground(theme.ColorAccent)

	statusBarStyles = kit.StatusBarStyles{
		Bar:     lipgloss.NewStyle().Background(theme.ColorBarBackground),
		Message: lipgloss.NewStyle().Foreground(theme.ColorText),
		Error:   lipgloss.NewStyle().Foreground(theme.ColorAlert).Bold(true),
		Help:    lipgloss.NewStyle().Foreground(theme.ColorHelp),
	}
	commandBarStyles = kit.CommandBarStyles{
		Bar:        lipgloss.NewStyle().Foreground(theme.ColorText).Background(theme.ColorBarBackground),
		Suggestion: lipgloss.NewStyle().Foreground(theme.ColorDim),
	}
)
