package alarm

import (
	"testing"

	"bridgecontrol/internal/bridge"
	"bridgecontrol/internal/model"
)

func TestDockedWritebackErrorNotSwallowed(t *testing.T) {
	br := bridge.NewService(bridge.Options{})
	br.Register("B1", "A320")
	br.SetWritebackHook(func(id model.BridgeID) error {
		if id == "B1" {
			return model.ErrRecordWrite
		}
		return nil
	})
	svc := NewService(br, nil)
	if err := svc.ReportDocked("B1"); err == nil {
		t.Fatal("expected docked writeback error to propagate")
	}
}
