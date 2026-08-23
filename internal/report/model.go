package report

import (
	"time"

	"farmctl/internal/climate"
)

// WeeklyReport is the generated weekly environment report of a greenhouse.
type WeeklyReport struct {
	WindowID     string          `json:"window_id"`
	GreenhouseID string          `json:"greenhouse_id"`
	Period       string          `json:"period"`
	Summary      climate.Summary `json:"summary"`
	GeneratedAt  time.Time       `json:"generated_at"`
}
