// Package editor lets the user write text in their editor (see kit.EditorBin).
package editor

import "github.com/jaforsgren/LGTMFaster/internal/ui/kit"

// TempFilePattern names the markdown files text is edited in.
const TempFilePattern = "lgtmfaster_*.md"

// Edit lets the user write text in the editor, attached to this terminal, starting from initial.
// An editor that exits with an error (vim's :cq) aborts the edit.
func Edit(initial string) (string, error) {
	result, err := kit.EditText(TempFilePattern, initial)
	return result.Content, err
}
