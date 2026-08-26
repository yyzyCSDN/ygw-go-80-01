package bridge

import "bridgecontrol/internal/model"

type PositionRange struct {
	Min model.DoorHeight
	Max model.DoorHeight
}

func (r PositionRange) Contains(height model.DoorHeight) bool {
	return height >= r.Min && height <= r.Max
}

func liftRange(aircraft model.AircraftType) PositionRange {
	switch aircraft {
	case "A319", "B737", "B738", "CRJ900":
		return PositionRange{Min: 250, Max: 380}
	case "A320", "A321", "C919":
		return PositionRange{Min: 300, Max: 420}
	case "A330", "A350", "A380", "B747", "B767", "B777", "B787":
		return PositionRange{Min: 420, Max: 600}
	default:
		return PositionRange{Min: 0, Max: 600}
	}
}

func (s *Service) ValidateTarget(id model.BridgeID, target model.DoorHeight) error {
	bridge, err := s.Status(id)
	if err != nil {
		return err
	}
	if !liftRange(bridge.Aircraft).Contains(target) {
		return model.ErrHeightMismatch
	}
	return nil
}
