package main

import "bridgecontrol/internal/model"

type yardBridge struct {
	ID       model.BridgeID
	Aircraft model.AircraftType
}

func defaultYard() []yardBridge {
	return []yardBridge{
		{ID: "B1", Aircraft: "A320"},
		{ID: "B2", Aircraft: "A330"},
		{ID: "B3", Aircraft: "B737"},
		{ID: "B4", Aircraft: "B787"},
		{ID: "B5", Aircraft: "A321"},
		{ID: "B6", Aircraft: "B777"},
	}
}
