package panel

import (
	"sync"

	"bridgecontrol/internal/model"
)

type BridgeController interface {
	Mode(model.BridgeID) (model.ControlMode, error)
	SetMode(model.BridgeID, model.ControlMode) error
}

type Service struct {
	mu      sync.RWMutex
	bridges BridgeController
	modes   map[model.BridgeID]model.ControlMode
	schedule *queue
}

func NewService(bridges BridgeController) *Service {
	return &Service{
		bridges: bridges,
		modes:   make(map[model.BridgeID]model.ControlMode),
		schedule: newQueue(),
	}
}

func (s *Service) Takeover(id model.BridgeID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.applyRemoteMode(id, model.ControlRemote)
}

func (s *Service) Release(id model.BridgeID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.applyRemoteMode(id, model.ControlLocal)
}

func (s *Service) applyRemoteMode(id model.BridgeID, mode model.ControlMode) error {
	s.modes[id] = mode
	return s.bridges.SetMode(id, mode)
}

func (s *Service) Mode(id model.BridgeID) model.ControlMode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if mode, ok := s.modes[id]; ok {
		return mode
	}
	return model.ControlLocal
}
