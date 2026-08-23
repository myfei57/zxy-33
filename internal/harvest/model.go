package harvest

import "time"

// Batch is one registered harvest batch.
type Batch struct {
	ID           string    `json:"id"`
	GreenhouseID string    `json:"greenhouse_id"`
	Crop         string    `json:"crop"`
	Variety      string    `json:"variety"`
	WeightKG     float64   `json:"weight_kg"`
	PickedAt     time.Time `json:"picked_at"`
	Stored       bool      `json:"stored"`
	StoredAt     time.Time `json:"stored_at"`
	FileName     string    `json:"file_name"`
}

// Inventory tracks the stored stock of a greenhouse per crop.
type Inventory struct {
	GreenhouseID string    `json:"greenhouse_id"`
	Crop         string    `json:"crop"`
	TotalKG      float64   `json:"total_kg"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Summary is the weekly harvest aggregation of a greenhouse.
type Summary struct {
	Period       string    `json:"period"`
	GreenhouseID string    `json:"greenhouse_id"`
	TotalKG      float64   `json:"total_kg"`
	BatchCount   int       `json:"batch_count"`
	Crops        []string  `json:"crops"`
	CreatedAt    time.Time `json:"created_at"`
}
