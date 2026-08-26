package model

import "time"

type BridgeID string
type AircraftType string
type DoorHeight int
type CommandKind string

type BridgeState string

const (
	BridgeParked     BridgeState = "parked"
	BridgeExtending  BridgeState = "extending"
	BridgeAligned    BridgeState = "aligned"
	BridgeDocked     BridgeState = "docked"
	BridgeRetracting BridgeState = "retracting"
	BridgeLifting    BridgeState = "lifting"
)

type MatchState string

const (
	MatchIdle      MatchState = "idle"
	MatchMeasuring MatchState = "measuring"
	MatchMatched   MatchState = "matched"
	MatchMismatch  MatchState = "mismatch"
)

type InterlockState string

const (
	InterlockFree       InterlockState = "free"
	InterlockInterlocked InterlockState = "interlocked"
	InterlockReleased   InterlockState = "released"
)

type ControlMode string

const (
	ControlLocal  ControlMode = "local"
	ControlRemote ControlMode = "remote"
)

type Bridge struct {
	ID           BridgeID
	State        BridgeState
	Aircraft     AircraftType
	Height       DoorHeight
	TargetHeight DoorHeight
	Mode         ControlMode
	UpdatedAt    time.Time
}

type DockStep struct {
	Kind   CommandKind
	Target DoorHeight
}

type DockPlan struct {
	Bridge BridgeID
	Steps  []DockStep
}

type Command struct {
	ID        string
	Bridge    BridgeID
	Kind      CommandKind
	Detail    string
	CreatedAt time.Time
}
