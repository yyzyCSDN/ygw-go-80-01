package interlock

import "bridgecontrol/internal/model"

type Report struct {
	Bridge    model.BridgeID
	State     model.InterlockState
	Conflicts int
}

func (s *Service) Report(id model.BridgeID) Report {
	s.mu.RLock()
	defer s.mu.RUnlock()
	state := s.states[id]
	if state == "" {
		state = model.InterlockFree
	}
	return Report{
		Bridge:    id,
		State:     state,
		Conflicts: s.conflicts.Count(),
	}
}

func (s *Service) ReportAll() []Report {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Report, 0, len(s.states))
	for id, state := range s.states {
		out = append(out, Report{Bridge: id, State: state, Conflicts: s.conflicts.Count()})
	}
	return out
}
