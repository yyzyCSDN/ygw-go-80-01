package model

import "errors"

var (
	ErrBridgeNotFound  = errors.New("bridge not found")
	ErrDockFailed      = errors.New("dock failed")
	ErrLiftTimeout     = errors.New("lift wait timeout")
	ErrInterlockBlocked = errors.New("interlock blocked")
	ErrWindOverLimit   = errors.New("wind load over limit")
	ErrAlreadyDocked   = errors.New("bridge already docked")
	ErrNotDocked       = errors.New("bridge not docked")
	ErrHeightMismatch  = errors.New("door height mismatch")
	ErrInvalidState    = errors.New("invalid bridge state")
	ErrRemoteControl   = errors.New("bridge under remote control")
	ErrRecordClosed    = errors.New("command record closed")
	ErrRecordWrite     = errors.New("command record write failed")
	ErrUnknownAircraft = errors.New("unknown aircraft type")
)
