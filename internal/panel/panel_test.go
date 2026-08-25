package panel

import (
	"testing"

	"bridgecontrol/internal/model"
)

// stubController records every SetMode call so we can assert that takeover
// and release propagate the control mode to the bridge (the in-place side).
type stubController struct {
	bridge *model.Bridge
	calls  []setModeCall
}

type setModeCall struct {
	id   model.BridgeID
	mode model.ControlMode
}

func (c *stubController) Mode(id model.BridgeID) (model.ControlMode, error) {
	if c.bridge == nil {
		return "", model.ErrBridgeNotFound
	}
	return c.bridge.Mode, nil
}

func (c *stubController) SetMode(id model.BridgeID, mode model.ControlMode) error {
	c.calls = append(c.calls, setModeCall{id: id, mode: mode})
	if c.bridge == nil {
		return model.ErrBridgeNotFound
	}
	c.bridge.Mode = mode
	return nil
}

func newStub(id model.BridgeID) (*stubController, *model.Bridge) {
	b := &model.Bridge{ID: id, Mode: model.ControlLocal}
	return &stubController{bridge: b}, b
}

func TestTakeoverPropagatesRemoteToBridge(t *testing.T) {
	ctrl, bridge := newStub("B1")
	s := NewService(ctrl)

	if err := s.Takeover("B1"); err != nil {
		t.Fatalf("Takeover: %v", err)
	}

	// The panel records the takeover.
	if got := s.Mode("B1"); got != model.ControlRemote {
		t.Fatalf("panel Mode after takeover = %q, want remote", got)
	}
	// The takeover must propagate to the bridge so in-place components yield.
	if bridge.Mode != model.ControlRemote {
		t.Fatalf("bridge Mode after takeover = %q, want remote", bridge.Mode)
	}
	if len(ctrl.calls) != 1 || ctrl.calls[0].mode != model.ControlRemote {
		t.Fatalf("bridge SetMode calls = %+v, want one remote call", ctrl.calls)
	}
}

func TestReleasePropagatesLocalToBridge(t *testing.T) {
	ctrl, bridge := newStub("B1")
	bridge.Mode = model.ControlRemote
	s := NewService(ctrl)
	s.modes["B1"] = model.ControlRemote

	if err := s.Release("B1"); err != nil {
		t.Fatalf("Release: %v", err)
	}

	if got := s.Mode("B1"); got != model.ControlLocal {
		t.Fatalf("panel Mode after release = %q, want local", got)
	}
	if bridge.Mode != model.ControlLocal {
		t.Fatalf("bridge Mode after release = %q, want local", bridge.Mode)
	}
}

func TestModeDefaultsToLocal(t *testing.T) {
	ctrl, _ := newStub("B1")
	s := NewService(ctrl)
	if got := s.Mode("unknown"); got != model.ControlLocal {
		t.Fatalf("Mode for unknown bridge = %q, want local default", got)
	}
}

// TestTakeoverReleaseRoundTrip verifies the symmetry between Takeover and
// Release: both must touch the bridge so the in-place components see every
// transition and neither can leave the two sides out of sync.
func TestTakeoverReleaseRoundTrip(t *testing.T) {
	ctrl, bridge := newStub("B1")
	s := NewService(ctrl)

	if err := s.Takeover("B1"); err != nil {
		t.Fatalf("Takeover: %v", err)
	}
	if bridge.Mode != model.ControlRemote {
		t.Fatalf("after takeover bridge.Mode = %q, want remote", bridge.Mode)
	}

	if err := s.Release("B1"); err != nil {
		t.Fatalf("Release: %v", err)
	}
	if bridge.Mode != model.ControlLocal {
		t.Fatalf("after release bridge.Mode = %q, want local", bridge.Mode)
	}

	// Two propagations: remote (takeover) then local (release).
	if len(ctrl.calls) != 2 {
		t.Fatalf("SetMode called %d times, want 2", len(ctrl.calls))
	}
	if ctrl.calls[0].mode != model.ControlRemote || ctrl.calls[1].mode != model.ControlLocal {
		t.Fatalf("SetMode call sequence = %+v, want [remote local]", ctrl.calls)
	}
}
