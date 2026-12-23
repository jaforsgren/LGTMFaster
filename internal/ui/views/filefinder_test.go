package views

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
)

func finderTestFiles() []domain.FileDiff {
	changed := []domain.DiffHunk{{Lines: []domain.DiffLine{{Type: diffLineTypeAdd}, {Type: diffLineTypeAdd}, {Type: diffLineTypeDelete}, {Type: diffLineTypeCtx}}}}
	return []domain.FileDiff{
		{NewPath: "internal/ui/app.go", Hunks: changed},
		{NewPath: "internal/provider/azuredevops/client.go"},
		{NewPath: "README.md"},
		{OldPath: "internal/ui/old.go", IsDeleted: true},
	}
}

func TestFileFinder_ListsEveryFileWithItsChangesAndTheCurrentOneSelected(t *testing.T) {
	m := NewFileFinderView()
	m.SetSize(120, 40)
	m.Activate(finderTestFiles(), 2)

	if index, ok := m.SelectedFile(); !ok || index != 2 {
		t.Errorf("expected the current file selected, got %d", index)
	}
	view := ansi.Strip(m.View())
	for _, want := range []string{fileFinderTitle, "4/4", "internal/ui/app.go", "+2 -1", "internal/ui/old.go"} {
		if !strings.Contains(view, want) {
			t.Errorf("expected %q in:\n%s", want, view)
		}
	}
}

func TestFileFinder_OpensTheFuzzyMatchedFile(t *testing.T) {
	m := NewFileFinderView()
	m.SetSize(120, 40)
	m.Activate(finderTestFiles(), 0)

	for _, r := range "azcli" {
		m.HandleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if index, ok := m.SelectedFile(); !ok || index != 1 {
		t.Fatalf("expected the fuzzy match on the client, got %d", index)
	}
	if action, _ := m.HandleKey(tea.KeyMsg{Type: tea.KeyEnter}); action != kit.PickerActionPick {
		t.Error("expected enter to open the file")
	}
}
