package bridge

import (
	"context"

	"bridgecontrol/internal/model"
)

func (s *Service) Dock(ctx context.Context, id model.BridgeID) error {
	bridge, err := s.Status(id)
	if err != nil {
		return err
	}
	if err := guardDock(bridge); err != nil {
		return err
	}
	if s.safety != nil {
		if err := s.safety.CheckDock(ctx, id); err != nil {
			return err
		}
	}
	target := bridge.TargetHeight
	if plan, ok := s.Plan(id); ok {
		if liftTarget, found := plan.LiftTarget(); found {
			target = liftTarget
		}
	}
	if err := s.performDock(ctx, id, target); err != nil {
		s.rollbackAfterFailedDock(id)
		if s.alarm != nil {
			s.alarm.ReportDockFailure(id, err)
		}
		return err
	}
	s.updateState(id, model.BridgeDocked)
	if s.alarm != nil {
		if err := s.alarm.ReportDocked(id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Undock(ctx context.Context, id model.BridgeID) error {
	bridge, err := s.Status(id)
	if err != nil {
		return err
	}
	if err := guardUndock(bridge); err != nil {
		return err
	}
	if s.safety != nil {
		if err := s.safety.CheckUndock(ctx, id); err != nil {
			return err
		}
	}
	if err := s.actuator.Undock(id); err != nil {
		return err
	}
	s.updateState(id, model.BridgeRetracting)
	if s.alarm != nil {
		if err := s.alarm.ReportUndocked(id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) performDock(ctx context.Context, id model.BridgeID, target model.DoorHeight) error {
	if err := s.waitPosition(ctx, id, target); err != nil {
		return err
	}
	return s.actuator.Dock(id, target)
}

func (s *Service) rollbackAfterFailedDock(id model.BridgeID) {
	s.updateState(id, model.BridgeParked)
	s.mu.Lock()
	delete(s.plans, id)
	s.docked[id] = false
	s.targets[id] = 0
	s.mu.Unlock()
}
