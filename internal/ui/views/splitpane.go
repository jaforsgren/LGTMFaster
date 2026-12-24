package views

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
	"github.com/jaforsgren/LGTMFaster/internal/ui/theme"
)

const (
	favoriteMarker    = "★ "
	notFavoriteMarker = "  "
)

var (
	favoriteStyle = lipgloss.NewStyle().Foreground(theme.ColorHighlight)

	splitStyles = kit.SplitStyles{
		ListBorder:   mainWindowBorderColor,
		DetailBorder: detailPaneBorderColor,
		FocusBorder:  focusedPaneBorderColor,
		Title:        listTitleStyle,
		Muted:        listMutedStyle,
	}
)

func favoritePrefix(isFavorite bool) string {
	if isFavorite {
		return favoriteMarker
	}
	return notFavoriteMarker
}

func renderDetailRow(status domain.PipelineStatus, text string) string {
	return renderPipelineStatusIcon(status) + " " + listRowStyle.Render(text)
}
