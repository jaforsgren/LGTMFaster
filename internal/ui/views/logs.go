package views

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/jaforsgren/LGTMFaster/internal/logger"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
	"github.com/jaforsgren/LGTMFaster/internal/ui/theme"
)

var logViewStyles = kit.LogViewStyles{
	Box:   lipgloss.NewStyle().BorderForeground(theme.ColorPopup),
	Title: lipgloss.NewStyle().Foreground(theme.ColorAccent).Bold(true),
	Empty: lipgloss.NewStyle().Foreground(theme.ColorMuted).Italic(true),
	Line:  lipgloss.NewStyle().Foreground(theme.ColorLogText),
	Error: lipgloss.NewStyle().Foreground(theme.ColorError),
	Help:  lipgloss.NewStyle().Foreground(theme.ColorMuted).Italic(true),
}

// LogsViewModel is the :logs overlay over the session log.
type LogsViewModel struct {
	*kit.LogView
}

func NewLogsView() *LogsViewModel {
	return &LogsViewModel{kit.NewLogView(logViewStyles)}
}

// Activate shows the session log as it is now, coloured by level.
func (m *LogsViewModel) Activate() {
	entries := logger.GetLogs()
	lines := make([]kit.LogLine, len(entries))
	for i, entry := range entries {
		lines[i] = kit.LogLine{Timestamp: entry.Timestamp, Message: entry.Message, Error: entry.Level == logger.LevelError}
	}
	m.LogView.Activate(lines)
}
