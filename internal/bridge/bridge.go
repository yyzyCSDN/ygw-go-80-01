package bridge

import (
	"context"
	"sort"
	"sync"
	"time"

	"bridgecontrol/internal/model"
)

type HeightSource interface {
	HeightFor(model.AircraftType) (model.DoorHeight, bool)
}

type PlanSource interface {
	PlanFor(model.BridgeID) (model.DockPlan, bool)
}

type SafetyChecker interface {
	CheckDock(context.Context, model.BridgeID) error
	CheckUndock(context.Context, model.BridgeID) error
}

type AlarmReporter interface {
	ReportDockFailure(model.BridgeID, error)
	ReportDocked(model.BridgeID) error
	ReportUndocked(model.BridgeID) error
}

type PositionSensor interface {
	Reached(model.BridgeID, model.DoorHeight) bool
}

type Actuator interface {
	Dock(model.BridgeID, model.DoorHeight) error
	Undock(model.BridgeID) error
}

type Options struct {
	Heights     HeightSource
	Plans       PlanSource
	Safety      SafetyChecker
	Alarm       AlarmReporter
	Sensor      PositionSensor
	Actuator    Actuator
	LiftTimeout time.Duration
}

type Service struct {
	mu          sync.RWMutex
	bridges     map[model.BridgeID]*model.Bridge
	targets     map[model.BridgeID]model.DoorHeight
	plans       map[model.BridgeID]model.DockPlan
	heights     HeightSource
	plansSrc    PlanSource
	safety      SafetyChecker
	alarm       AlarmReporter
	sensor      PositionSensor
	actuator    Actuator
	liftTimeout time.Duration
	docked      map[model.BridgeID]bool
	bootstrap   map[model.BridgeID]model.Bridge
	writeback   func(model.BridgeID) error
	now         func() time.Time
}

func NewService(opts Options) *Service {
	if opts.LiftTimeout <= 0 {
		opts.LiftTimeout = 10 * time.Second
	}
	if opts.Sensor == nil {
		opts.Sensor = alwaysReached{}
	}
	if opts.Actuator == nil {
		opts.Actuator = defaultActuator{}
	}
	return &Service{
		bridges:     make(map[model.BridgeID]*model.Bridge),
		targets:     make(map[model.BridgeID]model.DoorHeight),
		plans:       make(map[model.BridgeID]model.DockPlan),
		docked:      make(map[model.BridgeID]bool),
		bootstrap:   make(map[model.BridgeID]model.Bridge),
		heights:     opts.Heights,
		plansSrc:    opts.Plans,
		safety:      opts.Safety,
		alarm:       opts.Alarm,
		sensor:      opts.Sensor,
		actuator:    opts.Actuator,
		liftTimeout: opts.LiftTimeout,
		now:         time.Now,
	}
}

func (s *Service) SetWritebackHook(fn func(model.BridgeID) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.writeback = fn
}

func (s *Service) SetHeights(h HeightSource) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.heights = h
}

func (s *Service) SetPlans(p PlanSource) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.plansSrc = p
}

func (s *Service) SetSafety(sc SafetyChecker) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.safety = sc
}

func (s *Service) SetAlarm(a AlarmReporter) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.alarm = a
}

func (s *Service) MarkDocked(id model.BridgeID) error {
	return s.persistDocked(id)
}

func (s *Service) persistDocked(id model.BridgeID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	bridge, ok := s.bridges[id]
	if !ok {
		return model.ErrBridgeNotFound
	}
	if s.writeback != nil {
		if err := s.writeback(id); err != nil {
			return err
		}
	}
	s.docked[id] = true
	bridge.State = model.BridgeDocked
	bridge.UpdatedAt = s.now().UTC()
	return nil
}

func (s *Service) MarkUndocked(id model.BridgeID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	bridge, ok := s.bridges[id]
	if !ok {
		return model.ErrBridgeNotFound
	}
	s.docked[id] = false
	bridge.State = model.BridgeRetracting
	bridge.UpdatedAt = s.now().UTC()
	return nil
}

func (s *Service) DockedRecord(id model.BridgeID) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.docked[id]
}

func (s *Service) CaptureBootstrap() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bootstrap = make(map[model.BridgeID]model.Bridge, len(s.bridges))
	for id, bridge := range s.bridges {
		s.bootstrap[id] = *bridge
	}
}

func (s *Service) BootstrapSnapshot() map[model.BridgeID]model.Bridge {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[model.BridgeID]model.Bridge, len(s.bootstrap))
	for id, bridge := range s.bootstrap {
		out[id] = bridge
	}
	return out
}

func (s *Service) Register(id model.BridgeID, aircraft model.AircraftType) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bridges[id] = &model.Bridge{
		ID:        id,
		State:     model.BridgeParked,
		Aircraft:  aircraft,
		Mode:      model.ControlLocal,
		UpdatedAt: s.now().UTC(),
	}
}

func (s *Service) Status(id model.BridgeID) (*model.Bridge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	bridge, ok := s.bridges[id]
	if !ok {
		return nil, model.ErrBridgeNotFound
	}
	clone := *bridge
	return &clone, nil
}

func (s *Service) Height(id model.BridgeID) (model.DoorHeight, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	bridge, ok := s.bridges[id]
	if !ok {
		return 0, model.ErrBridgeNotFound
	}
	return bridge.Height, nil
}

func (s *Service) TargetHeight(id model.BridgeID) (model.DoorHeight, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	bridge, ok := s.bridges[id]
	if !ok {
		return 0, model.ErrBridgeNotFound
	}
	return bridge.TargetHeight, nil
}

func (s *Service) SetTargetHeight(id model.BridgeID, target model.DoorHeight) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	bridge, ok := s.bridges[id]
	if !ok {
		return model.ErrBridgeNotFound
	}
	bridge.TargetHeight = target
	bridge.UpdatedAt = s.now().UTC()
	s.targets[id] = target
	return nil
}

func (s *Service) SyncHeight(id model.BridgeID, aircraft model.AircraftType) error {
	height, ok := s.readHeight(aircraft)
	if !ok {
		return model.ErrUnknownAircraft
	}
	return s.SetTargetHeight(id, height)
}

func (s *Service) readHeight(aircraft model.AircraftType) (model.DoorHeight, bool) {
	if s.heights == nil {
		return 0, false
	}
	return s.heights.HeightFor(aircraft)
}

func (s *Service) SyncPlan(id model.BridgeID) error {
	if s.plansSrc == nil {
		return nil
	}
	return s.redispatchPlan(id)
}

func (s *Service) redispatchPlan(id model.BridgeID) error {
	plan, ok := s.plansSrc.PlanFor(id)
	if !ok {
		return model.ErrBridgeNotFound
	}
	if err := plan.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	s.plans[id] = plan
	s.mu.Unlock()
	return nil
}

func (s *Service) WaitAligned(ctx context.Context, id model.BridgeID, target model.DoorHeight) error {
	return s.confirmPosition(ctx, id, target)
}

func (s *Service) confirmPosition(ctx context.Context, id model.BridgeID, target model.DoorHeight) error {
	if target < 0 {
		return model.ErrHeightMismatch
	}
	return s.waitPosition(ctx, id, target)
}

func (s *Service) Plan(id model.BridgeID) (model.DockPlan, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	plan, ok := s.plans[id]
	return plan, ok
}

func (s *Service) Mode(id model.BridgeID) (model.ControlMode, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	bridge, ok := s.bridges[id]
	if !ok {
		return "", model.ErrBridgeNotFound
	}
	return bridge.Mode, nil
}

func (s *Service) SetMode(id model.BridgeID, mode model.ControlMode) error {
	if !mode.Valid() {
		return model.ErrInvalidState
	}
	return s.applyMode(id, mode)
}

func (s *Service) applyMode(id model.BridgeID, mode model.ControlMode) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	bridge, ok := s.bridges[id]
	if !ok {
		return model.ErrBridgeNotFound
	}
	bridge.Mode = mode
	bridge.UpdatedAt = s.now().UTC()
	return nil
}

func (s *Service) All() []model.Bridge {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Bridge, 0, len(s.bridges))
	for _, bridge := range s.bridges {
		out = append(out, *bridge)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Service) Snapshot() map[model.BridgeID]model.Bridge {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[model.BridgeID]model.Bridge, len(s.bridges))
	for id, bridge := range s.bridges {
		out[id] = *bridge
	}
	return out
}

func (s *Service) Recover(snapshot map[model.BridgeID]model.Bridge) {
	s.recoverFrom(snapshot)
}

func (s *Service) recoverFrom(snapshot map[model.BridgeID]model.Bridge) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bridges = make(map[model.BridgeID]*model.Bridge, len(snapshot))
	s.docked = make(map[model.BridgeID]bool, len(snapshot))
	for id, bridge := range snapshot {
		clone := bridge
		clone.UpdatedAt = s.now().UTC()
		s.bridges[id] = &clone
		if clone.State == model.BridgeDocked {
			s.docked[id] = true
		}
	}
}

func (s *Service) updateState(id model.BridgeID, state model.BridgeState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if bridge, ok := s.bridges[id]; ok {
		bridge.State = state
		bridge.UpdatedAt = s.now().UTC()
	}
}

type alwaysReached struct{}

func (alwaysReached) Reached(model.BridgeID, model.DoorHeight) bool { return true }

type defaultActuator struct{}

func (defaultActuator) Dock(model.BridgeID, model.DoorHeight) error { return nil }

func (defaultActuator) Undock(model.BridgeID) error { return nil }
