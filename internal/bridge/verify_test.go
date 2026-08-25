package bridge

import (
	"context"
	"testing"
	"time"

	"bridgecontrol/internal/model"
)

type neverReached struct{}

func (neverReached) Reached(model.BridgeID, model.DoorHeight) bool { return false }

func TestLiftTimeoutRecovers(t *testing.T) {
	svc := NewService(Options{Sensor: neverReached{}, LiftTimeout: 40 * time.Millisecond})
	svc.Register("B1", "A320")
	err := svc.Lift(context.Background(), "B1", 390)
	if err == nil {
		t.Fatal("expected lift timeout")
	}
	bridge, _ := svc.Status("B1")
	if bridge.State != model.BridgeParked {
		t.Fatalf("bridge must recover to parked after timeout, got %s", bridge.State)
	}
}
