package interlock

import (
	"context"

	"bridgecontrol/internal/model"
)

func (s *Service) resolveBridge(id model.BridgeID) (*model.Bridge, error) {
	bridge, err := s.bridges.Status(id)
	if err != nil {
		return nil, err
	}
	if bridge == nil {
		return nil, model.ErrBridgeNotFound
	}
	if !bridge.State.Valid() {
		return nil, model.ErrInvalidState
	}
	if bridge.TargetHeight < 0 {
		return nil, model.ErrHeightMismatch
	}
	return bridge, nil
}

func (s *Service) CheckDock(ctx context.Context, id model.BridgeID) error {
	bridge, err := s.resolveBridge(id)
	if err != nil {
		return err
	}
	if bridge.State == model.BridgeDocked {
		return model.ErrAlreadyDocked
	}
	if err := s.wind.SafeForDock(); err != nil {
		s.reportBlocked(id, err)
		return err
	}
	target, err := s.bridges.TargetHeight(id)
	if err != nil {
		return err
	}
	if err := s.confirmLift(ctx, id, target); err != nil {
		s.reportBlocked(id, err)
		return err
	}
	return s.Lock(id)
}

func (s *Service) confirmLift(ctx context.Context, id model.BridgeID, target model.DoorHeight) error {
	if err := s.bridges.WaitAligned(ctx, id, target); err != nil {
		return err
	}
	height, err := s.bridges.Height(id)
	if err != nil {
		return err
	}
	if height != target {
		return model.ErrHeightMismatch
	}
	return nil
}

func (s *Service) CheckUndock(ctx context.Context, id model.BridgeID) error {
	bridge, err := s.bridges.Status(id)
	if err != nil {
		return err
	}
	if bridge == nil {
		return model.ErrBridgeNotFound
	}
	if bridge.State != model.BridgeDocked {
		return model.ErrNotDocked
	}
	if err := s.wind.SafeForDock(); err != nil {
		s.reportBlocked(id, err)
		return err
	}
	return nil
}
