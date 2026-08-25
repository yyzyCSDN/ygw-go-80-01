package model

func (s BridgeState) Valid() bool {
	switch s {
	case BridgeParked, BridgeExtending, BridgeAligned, BridgeDocked, BridgeRetracting, BridgeLifting:
		return true
	default:
		return false
	}
}

func (s MatchState) Valid() bool {
	switch s {
	case MatchIdle, MatchMeasuring, MatchMatched, MatchMismatch:
		return true
	default:
		return false
	}
}

func (s InterlockState) Valid() bool {
	switch s {
	case InterlockFree, InterlockInterlocked, InterlockReleased:
		return true
	default:
		return false
	}
}

func (m ControlMode) Valid() bool {
	return m == ControlLocal || m == ControlRemote
}
