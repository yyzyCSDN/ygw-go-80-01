package match

import "bridgecontrol/internal/model"

type HeightCache struct {
	entries map[model.AircraftType]model.DoorHeight
}

func NewHeightCache() *HeightCache {
	return &HeightCache{entries: make(map[model.AircraftType]model.DoorHeight)}
}

func (c *HeightCache) Get(aircraft model.AircraftType) (model.DoorHeight, bool) {
	height, ok := c.entries[aircraft]
	return height, ok
}

func (c *HeightCache) Set(aircraft model.AircraftType, height model.DoorHeight) {
	c.entries[aircraft] = height
}

func (c *HeightCache) Invalidate(aircraft model.AircraftType) {
	delete(c.entries, aircraft)
}

func (c *HeightCache) Snapshot() map[model.AircraftType]model.DoorHeight {
	out := make(map[model.AircraftType]model.DoorHeight, len(c.entries))
	for aircraft, height := range c.entries {
		out[aircraft] = height
	}
	return out
}
