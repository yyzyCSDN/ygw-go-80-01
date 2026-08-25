package bridge

import (
	"context"
	"testing"

	"bridgecontrol/internal/model"
)

func TestRegisterDefaultsToLocal(t *testing.T) {
	s := NewService(Options{})
	s.Register("B1", "A320")

	mode, err := s.Mode("B1")
	if err != nil {
		t.Fatalf("Mode: %v", err)
	}
	if mode != model.ControlLocal {
		t.Fatalf("new bridge mode = %q, want local", mode)
	}
}

func TestSetModeAppliesMode(t *testing.T) {
	s := NewService(Options{})
	s.Register("B1", "A320")

	if err := s.SetMode("B1", model.ControlRemote); err != nil {
		t.Fatalf("SetMode remote: %v", err)
	}

	mode, err := s.Mode("B1")
	if err != nil {
		t.Fatalf("Mode: %v", err)
	}
	if mode != model.ControlRemote {
		t.Fatalf("after SetMode remote, mode = %q, want remote", mode)
	}

	// Status must reflect the applied mode so telemetry/status report it.
	br, err := s.Status("B1")
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if br.Mode != model.ControlRemote {
		t.Fatalf("Status mode = %q, want remote", br.Mode)
	}

	if err := s.SetMode("B1", model.ControlLocal); err != nil {
		t.Fatalf("SetMode local: %v", err)
	}
	if mode, _ := s.Mode("B1"); mode != model.ControlLocal {
		t.Fatalf("after SetMode local, mode = %q, want local", mode)
	}
}

func TestSetModeRejectsInvalidMode(t *testing.T) {
	s := NewService(Options{})
	s.Register("B1", "A320")

	if err := s.SetMode("B1", model.ControlMode("bogus")); err == nil {
		t.Fatal("SetMode with invalid mode: want error, got nil")
	}
}

func TestSetModeUnknownBridge(t *testing.T) {
	s := NewService(Options{})
	if err := s.SetMode("missing", model.ControlRemote); err != model.ErrBridgeNotFound {
		t.Fatalf("SetMode on unknown bridge: err = %v, want ErrBridgeNotFound", err)
	}
}

// TestRequireLocalYieldsDuringTakeover is the core regression test for the bug:
// once the remote control room takes over, in-place operations must yield so
// they cannot override the freshly issued remote command.
func TestRequireLocalYieldsDuringTakeover(t *testing.T) {
	s := NewService(Options{})
	s.Register("B1", "A320")

	// In-place works before takeover.
	if err := s.SetTargetHeight("B1", 300); err != nil {
		t.Fatalf("SetTargetHeight: %v", err)
	}

	// Remote control room takes over; the mode must propagate to the bridge.
	if err := s.SetMode("B1", model.ControlRemote); err != nil {
		t.Fatalf("SetMode remote: %v", err)
	}

	// In-place operations must now yield to remote control.
	for _, op := range []string{"lift", "extend", "retract", "rotate", "move"} {
		var err error
		switch op {
		case "lift":
			err = s.Lift(context.Background(), "B1", 300)
		case "extend":
			err = s.Extend(context.Background(), "B1")
		case "retract":
			err = s.Retract(context.Background(), "B1")
		case "rotate":
			err = s.Rotate(context.Background(), "B1", 300)
		case "move":
			err = s.Move(context.Background(), "B1", 300)
		}
		if err != model.ErrRemoteControl {
			t.Fatalf("%s during remote takeover: err = %v, want ErrRemoteControl", op, err)
		}
	}

	// After release, in-place operations resume.
	if err := s.SetMode("B1", model.ControlLocal); err != nil {
		t.Fatalf("SetMode local: %v", err)
	}
	if err := s.Extend(context.Background(), "B1"); err != nil {
		t.Fatalf("Extend after release: %v", err)
	}
}
