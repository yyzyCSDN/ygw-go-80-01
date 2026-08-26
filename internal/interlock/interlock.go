package interlock

import (
	"context"
	"sort"
	"sync"

	"bridgecontrol/internal/model"
	"bridgecontrol/internal/wind"
)

type BridgeStateSource interface {
	Status(model.BridgeID) (*model.Bridge, error)
	Height(model.BridgeID) (model.DoorHeight, error)
	TargetHeight(model.BridgeID) (model.DoorHeight, error)
	WaitAligned(context.Context, model.BridgeID, model.DoorHeight) error
}

type AlarmSink interface {
	ReportInterlockBlocked(model.BridgeID, error)
}

type Options struct {
	Bridges BridgeStateSource
	Wind    *wind.Service
	Alarm   AlarmSink
}

type Service struct {
	mu      sync.RWMutex
	states  map[model.BridgeID]model.InterlockState
	bridges BridgeStateSource
	wind    *wind.Service
	alarm   AlarmSink
	conflicts *ConflictTable
}

func NewService(opts Options) *Service {
	return &Service{
		states:  make(map[model.BridgeID]model.InterlockState),
		bridges: opts.Bridges,
		wind:    opts.Wind,
		alarm:   opts.Alarm,
		conflicts: NewConflictTable(),
	}
}

func (s *Service) State(id model.BridgeID) model.InterlockState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if state, ok := s.states[id]; ok {
		return state
	}
	return model.InterlockFree
}

func (s *Service) Lock(id model.BridgeID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if state := s.states[id]; state == model.InterlockInterlocked {
		return model.ErrInterlockBlocked
	}
	s.states[id] = model.InterlockInterlocked
	return nil
}

func (s *Service) Release(id model.BridgeID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.states[id] = model.InterlockReleased
	return nil
}

func (s *Service) All() []model.BridgeID {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.BridgeID, 0, len(s.states))
	for id := range s.states {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func (s *Service) reportBlocked(id model.BridgeID, err error) {
	if s.alarm != nil {
		s.alarm.ReportInterlockBlocked(id, err)
	}
}

func (s *Service) ConflictTable() *ConflictTable {
	return s.conflicts
}

func (s *Service) CheckConflict(a, b model.BridgeID) error {
	if s.conflicts.ConflictsWith(a, b) {
		return model.ErrInterlockBlocked
	}
	return nil
}
