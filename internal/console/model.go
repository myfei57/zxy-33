package console

import (
	"time"

	"farmctl/internal/ns"
)

// GreenhouseView is the console projection of a greenhouse.
type GreenhouseView struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Model       string    `json:"model"`
	Park        string    `json:"park"`
	Zone        string    `json:"zone"`
	State       string    `json:"state"`
	CapacitySQM int       `json:"capacity_sqm"`
	SensorCount int       `json:"sensor_count"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ReadingView is the console projection of one environment reading.
type ReadingView struct {
	Seq          int       `json:"seq"`
	TempC        float64   `json:"temp_c"`
	Humidity     float64   `json:"humidity"`
	LightLux     float64   `json:"light_lux"`
	SoilMoisture float64   `json:"soil_moisture"`
	CollectedAt  time.Time `json:"collected_at"`
}

// RuleView is the console projection of one irrigation rule version.
type RuleView struct {
	ID              string    `json:"id"`
	Version         int       `json:"version"`
	SoilMoistureMin float64   `json:"soil_moisture_min"`
	TempMax         float64   `json:"temp_max"`
	PublishedAt     time.Time `json:"published_at"`
}

// WindowView is the console projection of an environment statistics window.
type WindowView struct {
	ID       string    `json:"id"`
	Period   string    `json:"period"`
	State    string    `json:"state"`
	Start    time.Time `json:"start"`
	End      time.Time `json:"end"`
	ClosedAt time.Time `json:"closed_at"`
}

// BatchView is the console projection of a harvest batch.
type BatchView struct {
	ID       string    `json:"id"`
	Crop     string    `json:"crop"`
	Variety  string    `json:"variety"`
	WeightKG float64   `json:"weight_kg"`
	PickedAt time.Time `json:"picked_at"`
	Stored   bool      `json:"stored"`
}

// QuotaView is the console projection of a sensor quota.
type QuotaView struct {
	Limit   int `json:"limit"`
	Current int `json:"current"`
}

// OverviewView drives the home page.
type OverviewView struct {
	ParkCount   int           `json:"park_count"`
	Greenhouses int           `json:"greenhouses"`
	Readings    int           `json:"readings"`
	Batches     int           `json:"batches"`
	Tree        []ns.TreeView `json:"tree"`
}
