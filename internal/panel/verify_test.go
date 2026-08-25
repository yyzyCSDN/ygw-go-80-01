package panel

import (
	"testing"

	"bridgecontrol/internal/bridge"
	"bridgecontrol/internal/model"
)

func TestRemoteStateSyncedToLocal(t *testing.T) {
	br := bridge.NewService(bridge.Options{})
	br.Register("B1", "A320")
	pnl := NewService(br)
	if err := pnl.Takeover("B1"); err != nil {
		t.Fatalf("takeover: %v", err)
	}
	mode, err := br.Mode("B1")
	if err != nil {
		t.Fatalf("mode: %v", err)
	}
	if mode != model.ControlRemote {
		t.Fatalf("remote state not synced to local control, got %s", mode)
	}
}
