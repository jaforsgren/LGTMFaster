package ui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenCommentsMarkdown_OpensTheEditorNotTheSystemApp(t *testing.T) {
	opened := recordOpened(t)
	m := sizedTestModel(t, layoutTestWidth, layoutTestHeight)
	t.Cleanup(func() {
		files, _ := filepath.Glob(filepath.Join(os.TempDir(), fmt.Sprintf(commentsMarkdownFilePattern, 0)))
		for _, file := range files {
			os.Remove(file)
		}
	})

	_, cmd := m.openCommentsMarkdown()

	if cmd == nil || len(*opened) != 0 {
		t.Errorf("expected an editor command and nothing handed to the system, got %v", *opened)
	}
}

func TestCommentsMarkdownClosed_RemovesTheFileAndReportsEditorErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "comments.md")
	if err := os.WriteFile(path, []byte("# Comments"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := sizedTestModel(t, layoutTestWidth, layoutTestHeight)

	m, _ = m.handleCommentsMarkdownClosed(CommentsMarkdownClosedMsg{path: path, err: errors.New("exit status 1")})

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("expected the markdown file to be removed")
	}
	if !strings.Contains(m.View(), "Editor error: exit status 1") {
		t.Error("expected the editor error in the status bar")
	}
}

func TestCommentsView_OpenReadOnlyKeyOpensTheEditorNotTheBrowser(t *testing.T) {
	opened := recordOpened(t)
	m := sizedTestModel(t, layoutTestWidth, layoutTestHeight)
	m.commentDetailView.Activate(nil, nil)
	t.Cleanup(func() {
		files, _ := filepath.Glob(filepath.Join(os.TempDir(), fmt.Sprintf(commentsMarkdownFilePattern, 0)))
		for _, file := range files {
			os.Remove(file)
		}
	})

	_, cmd := pressKey(t, m, keyOpenReadOnly)

	if cmd == nil || len(*opened) != 0 {
		t.Errorf("expected an editor command and nothing handed to the system, got %v", *opened)
	}
}
