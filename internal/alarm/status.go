package alarm

import (
	"sort"
	"sync"

	"bridgecontrol/internal/model"
)

type Level string

const (
	LevelInfo    Level = "info"
	LevelWarning Level = "warning"
	LevelCritical Level = "critical"
)

type Event struct {
	Bridge model.BridgeID
	Kind   model.CommandKind
	Level  Level
	Detail string
}

type Status struct {
	mu     sync.Mutex
	events []Event
}

func NewStatus() *Status {
	return &Status{}
}

func (s *Status) Add(event Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, event)
}

func (s *Status) List() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Event, len(s.events))
	copy(out, s.events)
	return out
}

func (s *Status) Summary() map[Level]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[Level]int{LevelInfo: 0, LevelWarning: 0, LevelCritical: 0}
	for _, event := range s.events {
		out[event.Level]++
	}
	return out
}

func (s *Status) CriticalBridges() []model.BridgeID {
	s.mu.Lock()
	defer s.mu.Unlock()
	seen := make(map[model.BridgeID]bool)
	for _, event := range s.events {
		if event.Level == LevelCritical {
			seen[event.Bridge] = true
		}
	}
	out := make([]model.BridgeID, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
