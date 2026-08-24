package ns

import "time"

// Park is a garden park that hosts multiple greenhouse zones.
type Park struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Location  string    `json:"location"`
	CreatedAt time.Time `json:"created_at"`
}

// Zone is an area inside a park that groups greenhouses.
type Zone struct {
	ID          string    `json:"id"`
	ParkID      string    `json:"park_id"`
	Name        string    `json:"name"`
	Greenhouses []string  `json:"greenhouses"`
	CreatedAt   time.Time `json:"created_at"`
}

// ParkView is the console projection of a park.
type ParkView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Location string `json:"location"`
}

// ZoneView is the console projection of a zone.
type ZoneView struct {
	ID          string   `json:"id"`
	ParkID      string   `json:"park_id"`
	Name        string   `json:"name"`
	Greenhouses []string `json:"greenhouses"`
}

// TreeView renders the park/zone/greenhouse hierarchy for the overview page.
type TreeView struct {
	Park  ParkView   `json:"park"`
	Zones []ZoneView `json:"zones"`
}
