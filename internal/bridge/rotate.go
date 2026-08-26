package bridge

import (
	"context"

	"bridgecontrol/internal/model"
)

func (s *Service) Rotate(ctx context.Context, id model.BridgeID, target model.DoorHeight) error {
	if err := s.requireLocal(id); err != nil {
		return err
	}
	bridge, err := s.Status(id)
	if err != nil {
		return err
	}
	if bridge.State == model.BridgeDocked {
		return model.ErrAlreadyDocked
	}
	if err := s.waitPosition(ctx, id, target); err != nil {
		s.updateState(id, model.BridgeParked)
		return err
	}
	s.updateState(id, model.BridgeExtending)
	return nil
}

func (s *Service) Prepare(ctx context.Context, id model.BridgeID) error {
	plan, ok := s.Plan(id)
	if !ok {
		return model.ErrBridgeNotFound
	}
	if err := plan.Validate(); err != nil {
		return err
	}
	for _, step := range plan.Steps {
		switch step.Kind {
		case model.CommandRotate:
			if err := s.Rotate(ctx, id, step.Target); err != nil {
				return err
			}
		case model.CommandExtend:
			if err := s.Extend(ctx, id); err != nil {
				return err
			}
		case model.CommandLift:
			if err := s.Lift(ctx, id, step.Target); err != nil {
				return err
			}
		}
	}
	return nil
}
