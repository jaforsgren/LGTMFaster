// Package theme is LGTMFaster's palette: every colour the UI packages use, under the semantic
// names LGTMFaster, cmdban and postOffice share (the values are each app's own), plus the base
// styles built from them.
package theme

import "github.com/charmbracelet/lipgloss"

// The semantic colours every app names the same.
const (
	ColorAccent   = lipgloss.Color("#7C3AED") // titles, the app's identity
	ColorFocus    = lipgloss.Color("11")      // focused pane border
	ColorWindow   = lipgloss.Color("81")      // main window border
	ColorPopup    = ColorAccent               // overlay border
	ColorSuccess  = lipgloss.Color("#10B981")
	ColorWarning  = lipgloss.Color("#F59E0B")
	ColorError    = lipgloss.Color("#EF4444")
	ColorInfo     = lipgloss.Color("#3B82F6")
	ColorMuted    = lipgloss.Color("#6B7280") // help, metadata
	ColorBorder   = lipgloss.Color("238")     // separators, rules
	ColorSelected = lipgloss.Color("#000000") // selected row background
	ColorText     = lipgloss.Color("7")
)

// LGTMFaster's own colours. The ANSI ones follow the terminal theme; the hex ones look the same
// everywhere.
const (
	ColorBarBackground = lipgloss.Color("#000000") // top, command and status bars
	ColorSelectedText  = lipgloss.Color("1")
	ColorLabel         = lipgloss.Color("214") // orange labels and highlights
	ColorHelp          = lipgloss.Color("246") // key hints, descriptions
	ColorDim           = lipgloss.Color("240") // headings, gutters, faded text
	ColorFaint         = lipgloss.Color("8")
	ColorTextBright    = lipgloss.Color("15")
	ColorTextLight     = lipgloss.Color("#F9FAFB")
	ColorTextSoft      = lipgloss.Color("#D1D5DB")
	ColorLogText       = lipgloss.Color("#E5E7EB")
	ColorSubtle        = lipgloss.Color("#9CA3AF")
	ColorOK            = lipgloss.Color("10") // ANSI green badges
	ColorAlert         = lipgloss.Color("9")  // ANSI red badges and errors in the bars
	ColorTitle         = lipgloss.Color("6")
	ColorShortcut      = lipgloss.Color("33")
	ColorListTitle     = lipgloss.Color("4")
	ColorDetailBorder  = lipgloss.Color("5")
	ColorSearchMatch   = lipgloss.Color("236")
	ColorSurface       = lipgloss.Color("#374151")
	ColorSurfaceDark   = lipgloss.Color("#1F2937")
	ColorHighlight     = lipgloss.Color("#FBBF24") // favorites, tasks, partial success
	ColorAuthored      = lipgloss.Color("#86EFAC")
	ColorOpened        = lipgloss.Color("#A855F7")
)

// Base styles every app names the same.
var (
	ErrorStyle      = lipgloss.NewStyle().Foreground(ColorError)
	SuccessStyle    = lipgloss.NewStyle().Foreground(ColorSuccess)
	WarningStyle    = lipgloss.NewStyle().Foreground(ColorWarning)
	InfoStyle       = lipgloss.NewStyle().Foreground(ColorInfo)
	MutedStyle      = lipgloss.NewStyle().Foreground(ColorMuted)
	AccentStyle     = lipgloss.NewStyle().Foreground(ColorAccent)
	DiffAddStyle    = SuccessStyle
	DiffDeleteStyle = ErrorStyle
)
