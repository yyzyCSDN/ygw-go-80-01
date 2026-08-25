package match

import "bridgecontrol/internal/model"

type DoorProfile struct {
	MinHeight model.DoorHeight
	MaxHeight model.DoorHeight
	Category  string
}

var doorProfiles = map[model.AircraftType]DoorProfile{
	"A319":  {MinHeight: 330, MaxHeight: 360, Category: "narrow"},
	"A320":  {MinHeight: 380, MaxHeight: 400, Category: "narrow"},
	"A321":  {MinHeight: 380, MaxHeight: 400, Category: "narrow"},
	"A330":  {MinHeight: 510, MaxHeight: 540, Category: "wide"},
	"A350":  {MinHeight: 520, MaxHeight: 560, Category: "wide"},
	"A380":  {MinHeight: 550, MaxHeight: 580, Category: "wide"},
	"B737":  {MinHeight: 340, MaxHeight: 360, Category: "narrow"},
	"B738":  {MinHeight: 340, MaxHeight: 360, Category: "narrow"},
	"B747":  {MinHeight: 530, MaxHeight: 560, Category: "wide"},
	"B767":  {MinHeight: 470, MaxHeight: 500, Category: "wide"},
	"B777":  {MinHeight: 510, MaxHeight: 540, Category: "wide"},
	"B787":  {MinHeight: 510, MaxHeight: 540, Category: "wide"},
	"C919":  {MinHeight: 380, MaxHeight: 400, Category: "narrow"},
	"CRJ900": {MinHeight: 290, MaxHeight: 320, Category: "regional"},
}

func Profile(aircraft model.AircraftType) (DoorProfile, bool) {
	profile, ok := doorProfiles[aircraft]
	return profile, ok
}
