package device

import "time"

// Action is a device command issued by the control chain.
type Action string

const (
	ActionOpen  Action = "open"
	ActionClose Action = "close"
	ActionOn    Action = "on"
	ActionOff   Action = "off"
)

// Actuator is a registered control device inside a greenhouse.
type Actuator struct {
	ID           string    `json:"id"`
	GreenhouseID string    `json:"greenhouse_id"`
	Kind         string    `json:"kind"`
	Label        string    `json:"label"`
	State        string    `json:"state"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ExecutionRecord is the durable trace of one actuator command.
type ExecutionRecord struct {
	ID           string    `json:"id"`
	GreenhouseID string    `json:"greenhouse_id"`
	DeviceID     string    `json:"device_id"`
	Action       Action    `json:"action"`
	Result       string    `json:"result"`
	ExecutedAt   time.Time `json:"executed_at"`
}
