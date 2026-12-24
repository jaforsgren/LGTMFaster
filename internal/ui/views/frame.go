package views

import (
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
	"github.com/jaforsgren/LGTMFaster/internal/ui/theme"
)

var (
	mainWindowBorderColor  = theme.ColorWindow
	detailPaneBorderColor  = theme.ColorDetailBorder
	focusedPaneBorderColor = theme.ColorFocus
)

// MainWindowContentSize is the room left for a view's content once the main window's border and
// padding are taken from an outer area of outerWidth x outerHeight.
func MainWindowContentSize(outerWidth, outerHeight int) (int, int) {
	return kit.PaneContentSize(outerWidth, outerHeight)
}

// RenderMainWindow frames content that was laid out for innerWidth x innerHeight.
func RenderMainWindow(content string, innerWidth, innerHeight int) string {
	return kit.RenderPane(content, innerWidth, innerHeight, mainWindowBorderColor)
}
