package audit

import "time"

// Event is one auditable fact in the greenhouse operation trail.
type Event struct {
	ID           string    `json:"id"`
	Type         string    `json:"type"`
	EntityID     string    `json:"entity_id"`
	GreenhouseID string    `json:"greenhouse_id"`
	Message      string    `json:"message"`
	Success      bool      `json:"success"`
	At           time.Time `json:"at"`
}
