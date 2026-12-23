// Kit file: keep in sync with LGTMFaster/internal/ui/kit/statusbar.go.

package kit

import "github.com/charmbracelet/lipgloss"

const statusBarPaddingCols = 2

// StatusBarStyles colour the status bar; Bar's horizontal padding is set by the bar itself.
type StatusBarStyles struct {
	Bar     lipgloss.Style
	Message lipgloss.Style
	Error   lipgloss.Style
	Help    lipgloss.Style
}

// StatusBar is the message row over the help row, StatusBarHeight rows in all.
type StatusBar struct {
	styles  StatusBarStyles
	width   int
	message string
	isError bool
}

func NewStatusBar(styles StatusBarStyles) *StatusBar {
	return &StatusBar{styles: styles}
}

func (b *StatusBar) SetWidth(width int) {
	b.width = width
}

func (b *StatusBar) SetMessage(message string, isError bool) {
	b.message = message
	b.isError = isError
}

func (b *StatusBar) ClearMessage() {
	b.SetMessage("", false)
}

func (b *StatusBar) Message() string {
	return b.message
}

func (b *StatusBar) IsError() bool {
	return b.isError
}

// View renders the message over help in exactly StatusBarHeight rows; both are truncated, because
// wrapping would push the layout past the terminal.
func (b *StatusBar) View(help string) string {
	maxWidth := max(b.width-statusBarPaddingCols, 0)
	messageStyle := b.styles.Message
	if b.isError {
		messageStyle = b.styles.Error
	}
	message := messageStyle.Render(TruncateEnd(b.message, maxWidth))
	hints := b.styles.Help.Render(TruncateEnd(help, maxWidth))
	return b.styles.Bar.Padding(0, statusBarPaddingCols/2).Width(b.width).Render(message + "\n" + hints)
}
