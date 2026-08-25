package bridge

import "bridgecontrol/internal/model"

func guardDock(bridge *model.Bridge) error {
	if bridge == nil {
		return model.ErrBridgeNotFound
	}
	if bridge.State == model.BridgeDocked {
		return model.ErrAlreadyDocked
	}
	if bridge.State != model.BridgeAligned {
		return model.ErrInvalidState
	}
	if bridge.TargetHeight <= 0 {
		return model.ErrHeightMismatch
	}
	return nil
}

func guardUndock(bridge *model.Bridge) error {
	if bridge == nil {
		return model.ErrBridgeNotFound
	}
	if bridge.State != model.BridgeDocked {
		return model.ErrNotDocked
	}
	return nil
}

func guardLift(bridge *model.Bridge, target model.DoorHeight) error {
	if bridge == nil {
		return model.ErrBridgeNotFound
	}
	if bridge.State == model.BridgeDocked {
		return model.ErrAlreadyDocked
	}
	if target < 0 {
		return model.ErrHeightMismatch
	}
	return nil
}

func guardMove(bridge *model.Bridge, target model.DoorHeight) error {
	if bridge == nil {
		return model.ErrBridgeNotFound
	}
	if bridge.State == model.BridgeDocked {
		return model.ErrAlreadyDocked
	}
	if bridge.Mode == model.ControlRemote {
		return model.ErrRemoteControl
	}
	if target < 0 {
		return model.ErrHeightMismatch
	}
	return nil
}
