package greenhouse

import "time"

// State is the operating mode of a greenhouse.
type State string

const (
	StateAuto        State = "auto"
	StateManual      State = "manual"
	StateMaintenance State = "maintenance"
)

// Greenhouse is a registered planting house with its current state.
type Greenhouse struct {
	ID          string    `json:"id"`
	ParkID      string    `json:"park_id"`
	ZoneID      string    `json:"zone_id"`
	Name        string    `json:"name"`
	Model       string    `json:"model"`
	State       State     `json:"state"`
	CapacitySQM int       `json:"capacity_sqm"`
	SensorCount int       `json:"sensor_count"`
	UpdatedAt   time.Time `json:"updated_at"`
	CreatedAt   time.Time `json:"created_at"`
}

// Device is an attached greenhouse device.
type Device struct {
	ID           string    `json:"id"`
	GreenhouseID string    `json:"greenhouse_id"`
	Kind         string    `json:"kind"`
	Label        string    `json:"label"`
	State        string    `json:"state"`
	UpdatedAt    time.Time `json:"updated_at"`
}
