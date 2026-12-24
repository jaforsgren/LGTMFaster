package views

import (
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
	"github.com/jaforsgren/LGTMFaster/internal/ui/theme"
)

type pipelineStatusAppearance struct {
	icon  string
	color lipgloss.Color
}

var pipelineStatusAppearances = map[domain.PipelineStatus]pipelineStatusAppearance{
	domain.PipelineStatusQueued:             {"○", theme.ColorSubtle},
	domain.PipelineStatusRunning:            {"●", theme.ColorInfo},
	domain.PipelineStatusWaitingForApproval: {"⏸", theme.ColorWarning},
	domain.PipelineStatusSucceeded:          {"✓", theme.ColorSuccess},
	domain.PipelineStatusPartiallySucceeded: {"!", theme.ColorHighlight},
	domain.PipelineStatusFailed:             {"✗", theme.ColorError},
	domain.PipelineStatusCanceled:           {"⊘", theme.ColorMuted},
	domain.PipelineStatusSkipped:            {"»", theme.ColorMuted},
}

const (
	runStageColumnWidth = 20
	// runCommitColumnWidth caps the commit message, which goes last so it never pushes other
	// columns out; runCommitDetailWidth caps it where it has a line of its own.
	runCommitColumnWidth = 50
	runCommitDetailWidth = 72
)

var (
	runStageColumn  = kit.ListColumn{Title: "Stage", Width: runStageColumnWidth}
	runCommitColumn = kit.ListColumn{Title: "Commit", Width: runCommitColumnWidth}
)

func runStageLabel(run domain.PipelineRun) string {
	return kit.ValueOrPlaceholder(run.CurrentStage)
}

func runCommitLabel(run domain.PipelineRun) string {
	return kit.ValueOrPlaceholder(run.CommitMessage)
}

var unknownPipelineStatusAppearance = pipelineStatusAppearance{"?", theme.ColorMuted}

func appearanceFor(status domain.PipelineStatus) pipelineStatusAppearance {
	if appearance, ok := pipelineStatusAppearances[status]; ok {
		return appearance
	}
	return unknownPipelineStatusAppearance
}

func renderPipelineStatusIcon(status domain.PipelineStatus) string {
	appearance := appearanceFor(status)
	return kit.RenderListIcon(appearance.icon, appearance.color)
}

func renderPipelineStatusLabel(status domain.PipelineStatus, width int) string {
	appearance := appearanceFor(status)
	return lipgloss.NewStyle().Foreground(appearance.color).
		Render(kit.PadToWidth(kit.TruncateEnd(status.Label(), width), width))
}

// formatElapsed is how long something that started has run: until it finished, else until now.
func formatElapsed(startedAt, finishedAt time.Time) string {
	if startedAt.IsZero() {
		return kit.EmptyPlaceholder
	}
	end := finishedAt
	if end.IsZero() {
		end = time.Now()
	}
	return end.Sub(startedAt).Round(time.Second).String()
}
