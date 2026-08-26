package bridge

import (
	"context"
	"time"

	"bridgecontrol/internal/model"
)

type Telemetry struct {
	ID        model.BridgeID
	State     model.BridgeState
	Height    model.DoorHeight
	Target    model.DoorHeight
	Mode      model.ControlMode
	UpdatedAt time.Time
}

func (s *Service) Move(ctx context.Context, id model.BridgeID, target model.DoorHeight) error {
	bridge, err := s.Status(id)
	if err != nil {
		return err
	}
	if err := guardMove(bridge, target); err != nil {
		return err
	}
	if err := s.Lift(ctx, id, target); err != nil {
		return err
	}
	return s.Extend(ctx, id)
}

func (s *Service) Telemetry(id model.BridgeID) (Telemetry, error) {
	bridge, err := s.Status(id)
	if err != nil {
		return Telemetry{}, err
	}
	return Telemetry{
		ID:        bridge.ID,
		State:     bridge.State,
		Height:    bridge.Height,
		Target:    bridge.TargetHeight,
		Mode:      bridge.Mode,
		UpdatedAt: bridge.UpdatedAt,
	}, nil
}

func (s *Service) TelemetryAll() []Telemetry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Telemetry, 0, len(s.bridges))
	for _, bridge := range s.bridges {
		out = append(out, Telemetry{
			ID:        bridge.ID,
			State:     bridge.State,
			Height:    bridge.Height,
			Target:    bridge.TargetHeight,
			Mode:      bridge.Mode,
			UpdatedAt: bridge.UpdatedAt,
		})
	}
	return out
}
