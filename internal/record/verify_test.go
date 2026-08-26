package record

import (
	"testing"
	"time"

	"bridgecontrol/internal/model"
)

func TestCommandDetailRoundTrip(t *testing.T) {
	svc, err := NewService(t.TempDir())
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	defer svc.Close()
	detail := "extend|gate-3|hold-position"
	if err := svc.Append(model.Command{
		Bridge:    "B1",
		Kind:      model.CommandDock,
		Detail:    detail,
		CreatedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatalf("append: %v", err)
	}
	commands, err := svc.ReadAll()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(commands) != 1 {
		t.Fatalf("expected 1 command, got %d", len(commands))
	}
	if commands[0].Detail != detail {
		t.Fatalf("detail corrupted on replay: got %q want %q", commands[0].Detail, detail)
	}
	if commands[0].Bridge != "B1" || commands[0].Kind != model.CommandDock {
		t.Fatalf("fields misaligned: bridge=%q kind=%q", commands[0].Bridge, commands[0].Kind)
	}
}
