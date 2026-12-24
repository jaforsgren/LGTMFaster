package views

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
	"github.com/jaforsgren/LGTMFaster/internal/ui/theme"
)

const (
	fileFinderTitle   = "Find file"
	fileFinderNoMatch = "No file matches."
	// fileFinderStatsWidth fits "+999 -999" and a little more.
	fileFinderStatsWidth = 11
)

var (
	fileFinderAddStyle = lipgloss.NewStyle().Foreground(theme.ColorSuccess)
	fileFinderDelStyle = lipgloss.NewStyle().Foreground(theme.ColorError)

	fileFinderStyles = kit.PickerStyles{
		Box:         lipgloss.NewStyle().BorderForeground(focusedPaneBorderColor),
		Title:       listTitleStyle,
		Row:         listRowStyle,
		SelectedRow: listSelectedRowStyle,
		Match:       lipgloss.NewStyle().Foreground(theme.ColorLabel).Bold(true),
		Muted:       listMutedStyle,
		Divider:     listDividerStyle,
	}
)

// fileFinderEntry is a file of the diff with how many lines it changes.
type fileFinderEntry struct {
	path    string
	added   int
	deleted int
}

// FileFinderViewModel fuzzy-finds a file of the diff, like telescope's find_files.
type FileFinderViewModel struct {
	*kit.Picker[fileFinderEntry]
}

func NewFileFinderView() *FileFinderViewModel {
	return &FileFinderViewModel{kit.NewPicker(fileFinderStyles, kit.PickerConfig[fileFinderEntry]{
		Title:       fileFinderTitle,
		NoMatch:     fileFinderNoMatch,
		Label:       func(entry fileFinderEntry) string { return entry.path },
		Detail:      renderFileFinderStats,
		DetailWidth: fileFinderStatsWidth,
	})}
}

// Activate lists the diff's files with the current one selected.
func (m *FileFinderViewModel) Activate(files []domain.FileDiff, currentFile int) {
	entries := make([]fileFinderEntry, len(files))
	for i, file := range files {
		added, deleted := countChangedLines(file)
		entries[i] = fileFinderEntry{path: getFilePath(file), added: added, deleted: deleted}
	}
	m.Picker.Activate(entries, currentFile)
}

// SelectedFile is the diff index of the selected file, false when nothing matches.
func (m *FileFinderViewModel) SelectedFile() (int, bool) {
	_, index, ok := m.Selected()
	return index, ok
}

func renderFileFinderStats(entry fileFinderEntry) string {
	return fileFinderAddStyle.Render(fmt.Sprintf("+%d", entry.added)) + " " +
		fileFinderDelStyle.Render(fmt.Sprintf("-%d", entry.deleted))
}

func countChangedLines(file domain.FileDiff) (int, int) {
	added, deleted := 0, 0
	for _, line := range fileDiffLines(file) {
		switch line.Type {
		case diffLineTypeAdd:
			added++
		case diffLineTypeDelete:
			deleted++
		}
	}
	return added, deleted
}
