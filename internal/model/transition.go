package model

func BridgeTransition(from, to BridgeState) bool {
	if !from.Valid() || !to.Valid() {
		return false
	}
	allowed := map[BridgeState]map[BridgeState]bool{
		BridgeParked: {
			BridgeExtending: true,
			BridgeLifting:   true,
		},
		BridgeExtending: {
			BridgeAligned:    true,
			BridgeParked:     true,
			BridgeLifting:    true,
		},
		BridgeLifting: {
			BridgeAligned: true,
			BridgeParked:  true,
		},
		BridgeAligned: {
			BridgeDocked:     true,
			BridgeRetracting: true,
			BridgeParked:     true,
		},
		BridgeDocked: {
			BridgeRetracting: true,
		},
		BridgeRetracting: {
			BridgeParked: true,
		},
	}
	return allowed[from][to]
}
