package bridge

import "bridgecontrol/internal/model"

type FleetSummary struct {
	Total      int
	Docked     int
	Parked     int
	Aligned    int
	Moving     int
	Remote     int
	DockedIDs  []model.BridgeID
	RemoteIDs  []model.BridgeID
}

func (s *Service) FleetSummary() FleetSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	summary := FleetSummary{}
	summary.Total = len(s.bridges)
	for _, bridge := range s.bridges {
		switch bridge.State {
		case model.BridgeDocked:
			summary.Docked++
			summary.DockedIDs = append(summary.DockedIDs, bridge.ID)
		case model.BridgeParked:
			summary.Parked++
		case model.BridgeAligned:
			summary.Aligned++
		default:
			summary.Moving++
		}
		if bridge.Mode == model.ControlRemote {
			summary.Remote++
			summary.RemoteIDs = append(summary.RemoteIDs, bridge.ID)
		}
	}
	return summary
}
