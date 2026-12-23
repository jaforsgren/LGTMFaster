package ui

import (
	"errors"
	"strings"
	"testing"

	"github.com/jaforsgren/LGTMFaster/internal/logger"
)

func TestSetStatus_ClearsUnlessANewerMessageReplacedIt(t *testing.T) {
	m := newTestModel(t)
	// The clear commands are timers; the messages they send are built here instead of waited for.
	m.setStatus("first")
	first := statusClearMsg{generation: m.statusBar.Generation()}
	m.setStatus("second")
	second := statusClearMsg{generation: m.statusBar.Generation()}

	updated, _ := m.Update(first)
	m = updated.(Model)
	if m.statusBar.Message() != "second" {
		t.Fatalf("a stale clear wiped %q", m.statusBar.Message())
	}
	updated, _ = m.Update(second)
	if msg := updated.(Model).statusBar.Message(); msg != "" {
		t.Errorf("expected the message cleared, got %q", msg)
	}
}

func TestSetError_ShowsAndLogsTheError(t *testing.T) {
	m := newTestModel(t)
	m.setError("Failed to save", errors.New("disk full"))

	if !m.statusBar.IsError() || m.statusBar.Message() != "Failed to save: disk full" {
		t.Errorf("status = %q (error %v)", m.statusBar.Message(), m.statusBar.IsError())
	}
	logs := logger.GetLogs()
	if last := logs[len(logs)-1]; last.Level != logger.LevelError || !strings.Contains(last.Message, "disk full") {
		t.Errorf("last log entry = %+v", last)
	}
}
