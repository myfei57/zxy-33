package quota

import "time"

// Config defines the sensor capacity for one greenhouse.
type Config struct {
	GreenhouseID string    `json:"greenhouse_id"`
	Limit        int       `json:"limit"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Usage tracks how many sensors currently occupy a greenhouse.
type Usage struct {
	GreenhouseID string    `json:"greenhouse_id"`
	Current      int       `json:"current"`
	UpdatedAt    time.Time `json:"updated_at"`
}
