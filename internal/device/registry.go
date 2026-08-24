package device

import "fmt"

// apply validates an action against the actuator kind and computes the next
// device state using the kind-specific runner.
func (s *Service) apply(a Actuator, action Action) (Actuator, error) {
	switch a.Kind {
	case "shutter":
		return RunShutter(a, action)
	case "valve":
		return RunValve(a, action)
	case "fan":
		return RunFan(a, action)
	default:
		return Actuator{}, fmt.Errorf("unknown actuator kind %q", a.Kind)
	}
}
