package views

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/jaforsgren/LGTMFaster/internal/logger"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
)

var logViewStyles = kit.LogViewStyles{
	Box:   lipgloss.NewStyle().BorderForeground(lipgloss.Color("#7C3AED")),
	Title: lipgloss.NewStyle().Foreground(lipgloss.Color("#7C3AED")).Bold(true),
	Empty: lipgloss.NewStyle().Foreground(lipgloss.Color("#6B7280")).Italic(true),
	Line:  lipgloss.NewStyle().Foreground(lipgloss.Color("#E5E7EB")),
	Error: lipgloss.NewStyle().Foreground(lipgloss.Color("#EF4444")),
	Help:  lipgloss.NewStyle().Foreground(lipgloss.Color("#6B7280")).Italic(true),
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
