package ui

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
)

var updateCommandsDoc = flag.Bool("update", false, "rewrite docs/commands-and-keys.md from the registry")

var commandsDocPath = filepath.Join("..", "..", "docs", "commands-and-keys.md")

func TestCommandsDoc(t *testing.T) {
	want := NewCommandRegistry().CommandsDoc()
	if *updateCommandsDoc {
		if err := os.WriteFile(commandsDocPath, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(commandsDocPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s is stale; regenerate it with: go test ./internal/ui -run TestCommandsDoc -update", commandsDocPath)
	}
}
