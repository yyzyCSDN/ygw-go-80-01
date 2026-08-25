package wind

import (
	"sync"
	"time"

	"bridgecontrol/internal/model"
)

type Service struct {
	mu        sync.RWMutex
	speed     float64
	threshold float64
	samples   []Sample
}

func NewService(threshold float64) *Service {
	if threshold <= 0 {
		threshold = 20
	}
	return &Service{threshold: threshold}
}

func (s *Service) Report(speed float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.speed = speed
	s.samples = append(s.samples, Sample{Speed: speed, At: time.Now().UTC()})
}

func (s *Service) Speed() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.speed
}

func (s *Service) OverLimit() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.speed >= s.threshold
}

func (s *Service) Threshold() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.threshold
}

func (s *Service) SafeForDock() error {
	if s.OverLimit() {
		return model.ErrWindOverLimit
	}
	return nil
}
