package views

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
	"github.com/jaforsgren/LGTMFaster/internal/ui/theme"
)

const (
	listDividerRows = 1
	// listChromeRows is every row of a list view that is not a list row.
	listChromeRows = kit.ListTitleRows + kit.ListHeaderRows + kit.ListScrollInfoRows + kit.ListFilterRows
)

var (
	listHeaderStyle      = lipgloss.NewStyle().Foreground(theme.ColorDim).Bold(true)
	listSelectedRowStyle = lipgloss.NewStyle().Foreground(theme.ColorSelectedText).Background(theme.ColorSelected).Bold(true)
	listRowStyle         = lipgloss.NewStyle().Foreground(theme.ColorText)
	listMutedStyle       = lipgloss.NewStyle().Foreground(theme.ColorFaint)
	listTitleStyle       = lipgloss.NewStyle().Foreground(theme.ColorListTitle)
	listDividerStyle     = lipgloss.NewStyle().Foreground(theme.ColorBorder)
	detailLabelStyle     = lipgloss.NewStyle().Foreground(theme.ColorLabel).Bold(true)
	detailValueStyle     = lipgloss.NewStyle().Foreground(theme.ColorTextBright)
	searchLabelStyle     = lipgloss.NewStyle().Foreground(theme.ColorWarning).Bold(true)
	searchMatchStyle     = lipgloss.NewStyle().Background(theme.ColorSearchMatch)

	listStyles = kit.ListStyles{
		Title:       listTitleStyle,
		Header:      listHeaderStyle,
		Row:         listRowStyle,
		SelectedRow: listSelectedRowStyle,
		Muted:       listMutedStyle,
		Divider:     listDividerStyle,
		DetailLabel: detailLabelStyle,
	}
	fieldStyles = kit.FieldStyles{Label: searchLabelStyle, Query: listRowStyle, Muted: listMutedStyle}
)
