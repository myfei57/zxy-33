package device

import "fmt"

// RunFan powers a ventilation fan on or off.
func RunFan(a Actuator, action Action) (Actuator, error) {
	switch action {
	case ActionOn:
		a.State = "on"
	case ActionOff:
		a.State = "off"
	default:
		return Actuator{}, fmt.Errorf("fan does not support action %q", action)
	}
	return a, nil
}
