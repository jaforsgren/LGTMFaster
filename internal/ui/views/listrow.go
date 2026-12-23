package views

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
)

const (
	listDividerRows = 1
	// listChromeRows is every row of a list view that is not a list row.
	listChromeRows = kit.ListTitleRows + kit.ListHeaderRows + kit.ListScrollInfoRows + kit.ListFilterRows
)

var (
	listHeaderStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Bold(true)
	listSelectedRowStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Background(lipgloss.Color("#000000")).Bold(true)
	listRowStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("7"))
	listMutedStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	listTitleStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("4"))
	listDividerStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("238"))
	detailLabelStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
	detailValueStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("15"))
	searchLabelStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#F59E0B")).Bold(true)
	searchMatchStyle     = lipgloss.NewStyle().Background(lipgloss.Color("236"))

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
