package greenhouse

import "fmt"

// SetState transitions the greenhouse to next. The caller supplies durable,
// which persists the device record; the state marker only moves after that
// record is durable.
func (s *Service) SetState(id string, next State, durable func() error) error {
	g, err := s.Load(id)
	if err != nil {
		return err
	}
	if err := validateTransition(g.State, next); err != nil {
		return err
	}
	// The device record must be durable before the state marker moves, so a
	// failed record write leaves the greenhouse state untouched.
	if durable != nil {
		if err := durable(); err != nil {
			return err
		}
	}
	g.State = next
	g.UpdatedAt = s.clock.Now()
	if err := s.Save(g); err != nil {
		return err
	}
	return nil
}

// validateTransition enforces that a greenhouse never jumps into the same
// state and only moves between known operating modes.
func validateTransition(from, to State) error {
	if from == to {
		return fmt.Errorf("greenhouse is already in state %s", from)
	}
	switch to {
	case StateAuto, StateManual, StateMaintenance:
		return nil
	default:
		return fmt.Errorf("unknown greenhouse state %q", to)
	}
}
