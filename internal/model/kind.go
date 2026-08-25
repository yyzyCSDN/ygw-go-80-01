package model

const (
	CommandExtend    CommandKind = "extend"
	CommandLift      CommandKind = "lift"
	CommandRotate    CommandKind = "rotate"
	CommandLock      CommandKind = "lock"
	CommandUnlock    CommandKind = "unlock"
	CommandRetract   CommandKind = "retract"
	CommandDock      CommandKind = "dock"
	CommandUndock    CommandKind = "undock"
	CommandEmergency CommandKind = "emergency"
)

func (k CommandKind) Valid() bool {
	switch k {
	case CommandExtend, CommandLift, CommandRotate, CommandLock, CommandUnlock, CommandRetract, CommandDock, CommandUndock, CommandEmergency:
		return true
	default:
		return false
	}
}
