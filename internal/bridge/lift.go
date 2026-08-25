package bridge

import (
	"context"
	"time"

	"bridgecontrol/internal/model"
)

func (s *Service) Lift(ctx context.Context, id model.BridgeID, target model.DoorHeight) error {
	if err := s.requireLocal(id); err != nil {
		return err
	}
	if err := s.ValidateTarget(id, target); err != nil {
		return err
	}
	bridge, err := s.Status(id)
	if err != nil {
		return err
	}
	if err := guardLift(bridge, target); err != nil {
		return err
	}
	s.updateState(id, model.BridgeLifting)
	if err := s.waitPosition(ctx, id, target); err != nil {
		s.recoverFromLiftTimeout(id)
		return err
	}
	s.applyHeight(id, target)
	s.updateState(id, model.BridgeAligned)
	return nil
}

func (s *Service) recoverFromLiftTimeout(id model.BridgeID) {
	s.updateState(id, model.BridgeParked)
	s.mu.Lock()
	s.targets[id] = 0
	delete(s.plans, id)
	s.docked[id] = false
	s.mu.Unlock()
}

func (s *Service) Extend(ctx context.Context, id model.BridgeID) error {
	if err := s.requireLocal(id); err != nil {
		return err
	}
	bridge, err := s.Status(id)
	if err != nil {
		return err
	}
	if bridge.State != model.BridgeParked && bridge.State != model.BridgeAligned {
		return model.ErrInvalidState
	}
	s.updateState(id, model.BridgeExtending)
	if err := s.waitPosition(ctx, id, bridge.TargetHeight); err != nil {
		s.updateState(id, model.BridgeParked)
		return err
	}
	s.updateState(id, model.BridgeAligned)
	return nil
}

func (s *Service) Retract(ctx context.Context, id model.BridgeID) error {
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
	s.updateState(id, model.BridgeRetracting)
	if err := s.waitPosition(ctx, id, 0); err != nil {
		s.updateState(id, model.BridgeParked)
		return err
	}
	s.applyHeight(id, 0)
	s.updateState(id, model.BridgeParked)
	return nil
}

func (s *Service) waitPosition(ctx context.Context, id model.BridgeID, target model.DoorHeight) error {
	timeout := s.liftTimeout
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining < timeout {
			timeout = remaining
		}
	}
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return model.ErrLiftTimeout
		case <-timer.C:
			return model.ErrLiftTimeout
		case <-ticker.C:
			if s.sensor.Reached(id, target) {
				return nil
			}
		}
	}
}

func (s *Service) applyHeight(id model.BridgeID, height model.DoorHeight) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if bridge, ok := s.bridges[id]; ok {
		bridge.Height = height
		bridge.UpdatedAt = s.now().UTC()
	}
}

func (s *Service) requireLocal(id model.BridgeID) error {
	mode, err := s.Mode(id)
	if err != nil {
		return err
	}
	if mode == model.ControlRemote {
		return model.ErrRemoteControl
	}
	return nil
}
