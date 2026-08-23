package irrigation

import (
	"time"
)

// Action is the control decision produced by a rule evaluation.
type Action string

const (
	ActionIrrigate  Action = "irrigate"
	ActionVentilate Action = "ventilate"
	ActionNone      Action = "none"
)

// Verdict is the result of evaluating one reading against the current rule.
type Verdict struct {
	GreenhouseID string    `json:"greenhouse_id"`
	RuleID       string    `json:"rule_id"`
	RuleVersion  int       `json:"rule_version"`
	Moisture     float64   `json:"moisture"`
	TempC        float64   `json:"temp_c"`
	Action       Action    `json:"action"`
	Reason       string    `json:"reason"`
	DecidedAt    time.Time `json:"decided_at"`
}

// ScheduleItem is one planned evaluation slot shown on the control console.
type ScheduleItem struct {
	GreenhouseID string    `json:"greenhouse_id"`
	Slot         string    `json:"slot"`
	StartsAt     time.Time `json:"starts_at"`
	RuleVersion  int       `json:"rule_version"`
}

// EvaluateRequest is the input for a manual rule evaluation.
type EvaluateRequest struct {
	GreenhouseID string  `json:"greenhouse_id"`
	Moisture     float64 `json:"moisture"`
	TempC        float64 `json:"temp_c"`
}
