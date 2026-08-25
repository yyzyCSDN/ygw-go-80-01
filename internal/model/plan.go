package model

func (p DockPlan) Validate() error {
	if p.Bridge == "" {
		return ErrBridgeNotFound
	}
	if len(p.Steps) == 0 {
		return ErrInvalidState
	}
	seen := make(map[CommandKind]bool)
	for _, step := range p.Steps {
		if !step.Kind.Valid() {
			return ErrInvalidState
		}
		if step.Target < 0 {
			return ErrInvalidState
		}
		if seen[step.Kind] {
			return ErrInvalidState
		}
		seen[step.Kind] = true
	}
	return nil
}

func (p DockPlan) LiftTarget() (DoorHeight, bool) {
	for _, step := range p.Steps {
		if step.Kind == CommandLift {
			return step.Target, true
		}
	}
	return 0, false
}
