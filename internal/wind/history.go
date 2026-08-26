package wind

import (
	"time"
)

type Sample struct {
	Speed float64
	At    time.Time
}

func (s *Service) Samples() []Sample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Sample, len(s.samples))
	copy(out, s.samples)
	return out
}

func (s *Service) MaxGust() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var max float64
	for _, sample := range s.samples {
		if sample.Speed > max {
			max = sample.Speed
		}
	}
	return max
}

func (s *Service) SampleCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.samples)
}
