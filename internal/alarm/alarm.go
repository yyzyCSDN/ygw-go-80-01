package alarm

import (
	"sync"
	"time"

	"bridgecontrol/internal/model"
	"bridgecontrol/internal/record"
)

type BridgeStateWriter interface {
	MarkDocked(model.BridgeID) error
	MarkUndocked(model.BridgeID) error
	DockedRecord(model.BridgeID) bool
	Snapshot() map[model.BridgeID]model.Bridge
	BootstrapSnapshot() map[model.BridgeID]model.Bridge
	Recover(map[model.BridgeID]model.Bridge)
}

type Service struct {
	mu        sync.Mutex
	bridges   BridgeStateWriter
	record    *record.Service
	failures  map[model.BridgeID][]string
	recovered int
	status    *Status
	dockRetries map[model.BridgeID]int
}

func NewService(bridges BridgeStateWriter, rec *record.Service) *Service {
	return &Service{
		bridges:  bridges,
		record:   rec,
		failures: make(map[model.BridgeID][]string),
		status:   NewStatus(),
		dockRetries: make(map[model.BridgeID]int),
	}
}

func (s *Service) ReportDockFailure(id model.BridgeID, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failures[id] = append(s.failures[id], err.Error())
	s.dockRetries[id]++
	s.appendCommand(id, "dock-failed", err.Error())
	s.status.Add(Event{Bridge: id, Kind: "dock-failed", Level: LevelCritical, Detail: err.Error()})
}

func (s *Service) ReportDocked(id model.BridgeID) error {
	if err := s.bridges.MarkDocked(id); err != nil {
		return err
	}
	s.appendCommand(id, "docked", "")
	s.status.Add(Event{Bridge: id, Kind: model.CommandDock, Level: LevelInfo, Detail: ""})
	return nil
}

func (s *Service) ReportUndocked(id model.BridgeID) error {
	if err := s.bridges.MarkUndocked(id); err != nil {
		return err
	}
	s.appendCommand(id, "undocked", "")
	s.status.Add(Event{Bridge: id, Kind: model.CommandUndock, Level: LevelWarning, Detail: ""})
	return nil
}

func (s *Service) ReportInterlockBlocked(id model.BridgeID, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failures[id] = append(s.failures[id], err.Error())
	s.appendCommand(id, "interlock-blocked", err.Error())
	s.status.Add(Event{Bridge: id, Kind: "interlock-blocked", Level: LevelCritical, Detail: err.Error()})
}

func (s *Service) Failures(id model.BridgeID) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, len(s.failures[id]))
	copy(out, s.failures[id])
	return out
}

func (s *Service) RecoveredCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.recovered
}

func (s *Service) DockRetries(id model.BridgeID) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dockRetries[id]
}

func (s *Service) Status() *Status {
	return s.status
}

func (s *Service) appendCommand(id model.BridgeID, kind model.CommandKind, detail string) {
	if s.record == nil {
		return
	}
	_ = s.record.Append(model.Command{
		Bridge:    id,
		Kind:      kind,
		Detail:    detail,
		CreatedAt: time.Now().UTC(),
	})
}
