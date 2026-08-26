package match

import (
	"context"
	"sort"
	"sync"

	"bridgecontrol/internal/model"
)

type LiftController interface {
	SetTargetHeight(model.BridgeID, model.DoorHeight) error
	Lift(context.Context, model.BridgeID, model.DoorHeight) error
}

var aircraftHeights = map[model.AircraftType]model.DoorHeight{
	"A319": 340, "A320": 390, "A321": 390, "A330": 520, "A350": 540,
	"A380": 560, "B737": 350, "B738": 350, "B747": 540, "B767": 480,
	"B777": 520, "B787": 520, "C919": 390, "CRJ900": 300,
}

type Service struct {
	mu      sync.RWMutex
	cache   *HeightCache
	heights map[model.BridgeID]model.DoorHeight
	plans   map[model.BridgeID]model.DockPlan
	states  map[model.BridgeID]model.MatchState
	lifts   LiftController
	calibration *Calibration
}

func NewService(lifts LiftController) *Service {
	return &Service{
		cache:   NewHeightCache(),
		heights: make(map[model.BridgeID]model.DoorHeight),
		plans:   make(map[model.BridgeID]model.DockPlan),
		states:  make(map[model.BridgeID]model.MatchState),
		lifts:   lifts,
		calibration: NewCalibration(),
	}
}

func (s *Service) Measure(bridgeID model.BridgeID, aircraft model.AircraftType) (model.DoorHeight, error) {
	height, err := measureDoor(aircraft)
	if err != nil {
		return 0, err
	}
	height = s.calibration.Apply(aircraft, height)
	s.mu.Lock()
	s.cache.Set(aircraft, height)
	s.heights[bridgeID] = height
	s.plans[bridgeID] = buildDockPlan(bridgeID, height)
	s.states[bridgeID] = model.MatchMatched
	s.mu.Unlock()
	return height, nil
}

func (s *Service) Remeasure(bridgeID model.BridgeID, aircraft model.AircraftType) (model.DoorHeight, error) {
	height, err := measureDoor(aircraft)
	if err != nil {
		return 0, err
	}
	height = s.calibration.Apply(aircraft, height)
	s.mu.Lock()
	s.refreshHeight(bridgeID, aircraft, height)
	s.rebuildDockPlan(bridgeID, height)
	s.mu.Unlock()
	return height, nil
}

func (s *Service) rebuildDockPlan(bridgeID model.BridgeID, height model.DoorHeight) {
	plan := buildDockPlan(bridgeID, height)
	if err := plan.Validate(); err != nil {
		s.states[bridgeID] = model.MatchMismatch
		return
	}
	if target, ok := plan.LiftTarget(); ok && target > 0 {
		s.plans[bridgeID] = plan
		s.heights[bridgeID] = height
	}
	s.states[bridgeID] = model.MatchMatched
}

func (s *Service) refreshHeight(bridgeID model.BridgeID, aircraft model.AircraftType, height model.DoorHeight) {
	s.cache.Invalidate(aircraft)
	s.cache.Set(aircraft, height)
	s.heights[bridgeID] = height
	s.states[bridgeID] = model.MatchMatched
	if height <= 0 {
		s.states[bridgeID] = model.MatchMismatch
		return
	}
	s.heights[bridgeID] = height
}

func (s *Service) HeightFor(aircraft model.AircraftType) (model.DoorHeight, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cache.Get(aircraft)
}

func (s *Service) BridgeHeight(bridgeID model.BridgeID) (model.DoorHeight, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	height, ok := s.heights[bridgeID]
	return height, ok
}

func (s *Service) PlanFor(bridgeID model.BridgeID) (model.DockPlan, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	plan, ok := s.plans[bridgeID]
	return plan, ok
}

func (s *Service) State(bridgeID model.BridgeID) model.MatchState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if state, ok := s.states[bridgeID]; ok {
		return state
	}
	return model.MatchIdle
}

func (s *Service) Adjust(ctx context.Context, bridgeID model.BridgeID, aircraft model.AircraftType) error {
	height, err := s.Remeasure(bridgeID, aircraft)
	if err != nil {
		return err
	}
	if s.lifts == nil {
		return nil
	}
	if err := s.lifts.SetTargetHeight(bridgeID, height); err != nil {
		return err
	}
	if err := s.lifts.Lift(ctx, bridgeID, height); err != nil {
		s.markAdjustFailed(bridgeID)
		return err
	}
	s.mu.Lock()
	s.states[bridgeID] = model.MatchMatched
	s.mu.Unlock()
	return nil
}

func (s *Service) markAdjustFailed(bridgeID model.BridgeID) {
	s.mu.Lock()
	s.states[bridgeID] = model.MatchMismatch
	s.heights[bridgeID] = 0
	if _, ok := s.plans[bridgeID]; ok {
		delete(s.plans, bridgeID)
	}
	s.mu.Unlock()
}

func (s *Service) AircraftTypes() []model.AircraftType {
	out := make([]model.AircraftType, 0, len(aircraftHeights))
	for aircraft := range aircraftHeights {
		out = append(out, aircraft)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func (s *Service) Calibrate(aircraft model.AircraftType, offset model.DoorHeight) {
	s.calibration.Set(aircraft, offset)
}

func (s *Service) Calibration() *Calibration {
	return s.calibration
}

func measureDoor(aircraft model.AircraftType) (model.DoorHeight, error) {
	height, ok := aircraftHeights[aircraft]
	if !ok {
		return 0, model.ErrUnknownAircraft
	}
	return height, nil
}

func buildDockPlan(bridgeID model.BridgeID, height model.DoorHeight) model.DockPlan {
	return model.DockPlan{
		Bridge: bridgeID,
		Steps: []model.DockStep{
			{Kind: model.CommandRotate, Target: height},
			{Kind: model.CommandExtend, Target: height},
			{Kind: model.CommandLift, Target: height},
			{Kind: model.CommandLock, Target: height},
		},
	}
}
