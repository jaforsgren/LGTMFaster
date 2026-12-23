package ui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jaforsgren/LGTMFaster/internal/logger"
)

// statusClearDelay is how long a passing message stays in the status bar.
const statusClearDelay = 4 * time.Second

// statusClearMsg clears the message shown when it was scheduled, unless a newer one replaced it.
// The status generation is kit.StatusBar's, shared by every copy of the value-type Model.
type statusClearMsg struct {
	generation int
}

// setStatus shows an info message that clears itself.
func (m *Model) setStatus(msg string) tea.Cmd {
	m.statusBar.SetMessage(msg, false)
	return m.clearStatusLater()
}

// setError logs the failed operation and shows it as "op: err" until it clears itself.
func (m *Model) setError(op string, err error) tea.Cmd {
	logger.LogError(op, "", err)
	m.statusBar.SetMessage(fmt.Sprintf("%s: %v", op, err), true)
	return m.clearStatusLater()
}

// setWarning shows an error-coloured message without an underlying error (nothing selected, a
// partial failure already logged) that clears itself.
func (m *Model) setWarning(msg string) tea.Cmd {
	m.statusBar.SetMessage(msg, true)
	return m.clearStatusLater()
}

// clearStatusLater clears the message shown now after statusClearDelay; messages that should stay
// until replaced (progress, help) are set on the status bar directly.
func (m *Model) clearStatusLater() tea.Cmd {
	generation := m.statusBar.Generation()
	return tea.Tick(statusClearDelay, func(time.Time) tea.Msg {
		return statusClearMsg{generation: generation}
	})
}
