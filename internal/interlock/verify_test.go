package interlock

import (
	"context"
	"testing"
	"time"

	"bridgecontrol/internal/bridge"
	"bridgecontrol/internal/model"
	"bridgecontrol/internal/wind"
)

type neverReachedSensor struct{}

func (neverReachedSensor) Reached(model.BridgeID, model.DoorHeight) bool { return false }

func TestLiftWaitTimeoutHandled(t *testing.T) {
	br := bridge.NewService(bridge.Options{Sensor: neverReachedSensor{}, LiftTimeout: 40 * time.Millisecond})
	br.Register("B1", "A320")
	if err := br.SetTargetHeight("B1", 390); err != nil {
		t.Fatalf("set target: %v", err)
	}
	svc := NewService(Options{Bridges: br, Wind: wind.NewService(100)})
	if err := svc.CheckDock(context.Background(), "B1"); err == nil {
		t.Fatal("expected lift wait timeout to be handled as a dock failure")
	}
}
