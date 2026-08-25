package match

import (
	"sync"

	"bridgecontrol/internal/model"
)

type Calibration struct {
	mu     sync.RWMutex
	offset map[model.AircraftType]model.DoorHeight
}

func NewCalibration() *Calibration {
	return &Calibration{offset: make(map[model.AircraftType]model.DoorHeight)}
}

func (c *Calibration) Set(aircraft model.AircraftType, offset model.DoorHeight) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.offset[aircraft] = offset
}

func (c *Calibration) Offset(aircraft model.AircraftType) model.DoorHeight {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.offset[aircraft]
}

func (c *Calibration) Apply(aircraft model.AircraftType, nominal model.DoorHeight) model.DoorHeight {
	return nominal + c.Offset(aircraft)
}
