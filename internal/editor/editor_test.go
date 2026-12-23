package editor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// visualEnv is the editor variable kit.EditorBin reads first.
const visualEnv = "VISUAL"

func TestEdit_ReturnsWhatTheEditorSaved(t *testing.T) {
	script := filepath.Join(t.TempDir(), "editor.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf edited >> \"$1\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv(visualEnv, script)

	text, err := Edit("start ")

	if err != nil || text != "start edited" {
		t.Errorf("expected %q, got %q, %v", "start edited", text, err)
	}
}

func TestEdit_AbortsWhenTheEditorFails(t *testing.T) {
	t.Setenv(visualEnv, "false")

	if _, err := Edit(""); err == nil || !strings.Contains(err.Error(), "nothing was saved") {
		t.Errorf("expected the edit aborted, got %v", err)
	}
}
