package bridge

import (
	"testing"

	"bridgecontrol/internal/model"
)

func TestRecoveryUsesLatestSnapshot(t *testing.T) {
	svc := NewService(Options{})
	svc.Register("B1", "A320")
	svc.CaptureBootstrap()
	svc.updateState("B1", model.BridgeDocked)
	snapshot := svc.Snapshot()
	svc.Recover(snapshot)
	bridge, _ := svc.Status("B1")
	if bridge.State != model.BridgeDocked {
		t.Fatalf("recovery must use the latest snapshot, got %s", bridge.State)
	}
}
