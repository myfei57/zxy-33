package device

import "fmt"

// RunShutter moves a roller shutter between open and closed.
func RunShutter(a Actuator, action Action) (Actuator, error) {
	switch action {
	case ActionOpen:
		a.State = "open"
	case ActionClose:
		a.State = "closed"
	default:
		return Actuator{}, fmt.Errorf("shutter does not support action %q", action)
	}
	return a, nil
}
