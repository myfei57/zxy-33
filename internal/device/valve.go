package device

import "fmt"

// RunValve switches an irrigation valve between open and closed.
func RunValve(a Actuator, action Action) (Actuator, error) {
	switch action {
	case ActionOpen:
		a.State = "open"
	case ActionClose:
		a.State = "closed"
	default:
		return Actuator{}, fmt.Errorf("valve does not support action %q", action)
	}
	return a, nil
}
