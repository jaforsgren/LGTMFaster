package views

import (
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jaforsgren/LGTMFaster/internal/ui/theme"
)

const inlineCommentBoxInset = 4

type InlineCommentViewModel struct {
	textarea textarea.Model
	width    int
	height   int
	active   bool
	target   CommentTarget
}

func NewInlineCommentView() *InlineCommentViewModel {
	ta := textarea.New()
	ta.Placeholder = "Enter your inline comment..."
	ta.CharLimit = 10000
	ta.ShowLineNumbers = false

	return &InlineCommentViewModel{
		textarea: ta,
		active:   false,
	}
}

func (m *InlineCommentViewModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.textarea.SetWidth(width - 4)
	m.textarea.SetHeight(8)
}

// Activate opens the box for a comment on target, showing the code around it.
func (m *InlineCommentViewModel) Activate(target CommentTarget) {
	m.active = true
	m.target = target
	m.textarea.Focus()
	m.textarea.SetValue("")
}

func (m *InlineCommentViewModel) Deactivate() {
	m.active = false
	m.textarea.Blur()
	m.textarea.SetValue("")
}

func (m *InlineCommentViewModel) IsActive() bool {
	return m.active
}

func (m *InlineCommentViewModel) GetComment() string {
	return m.textarea.Value()
}

func (m *InlineCommentViewModel) GetValue() string {
	return m.textarea.Value()
}

func (m *InlineCommentViewModel) SetValue(value string) {
	m.textarea.SetValue(value)
}

func (m *InlineCommentViewModel) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.textarea, cmd = m.textarea.Update(msg)
	return cmd
}

func (m *InlineCommentViewModel) View() string {
	if !m.active {
		return ""
	}

	var b strings.Builder

	titleStyle := lipgloss.NewStyle().
		Foreground(theme.ColorAccent).
		Bold(true).
		Padding(1, 0)

	b.WriteString(titleStyle.Render("Add Inline Comment"))
	b.WriteString("\n")
	b.WriteString(detailValueStyle.Render(m.target.Describe()))
	b.WriteString("\n\n")
	b.WriteString(renderCodeSnippet(m.target.snippet, m.width-inlineCommentBoxInset*2))
	b.WriteString("\n\n")
	b.WriteString(m.textarea.View())
	b.WriteString("\n\n")

	helpStyle := lipgloss.NewStyle().
		Foreground(theme.ColorMuted).
		Italic(true)

	help := "Ctrl+S: Add Comment | Ctrl+G: Open in editor | Esc: Cancel"
	b.WriteString(helpStyle.Render(help))

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.ColorPopup).
		Padding(1, 2).
		Width(m.width - inlineCommentBoxInset)

	return boxStyle.Render(b.String())
}
