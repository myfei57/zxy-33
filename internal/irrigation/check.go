package irrigation

import (
	"fmt"
	"time"

	"farmctl/internal/climate"
	"farmctl/internal/device"
)

// Check evaluates one reading against the currently effective rule and
// executes the matching control device when needed. The effective rule is
// read fresh from the rule store on every evaluation so that a newly
// published version takes effect immediately.
func (s *Service) Check(r climate.Reading) (Verdict, error) {
	rule, err := s.climate.CurrentRule(r.GreenhouseID)
	if err != nil {
		return Verdict{}, err
	}
	v := Verdict{
		GreenhouseID: r.GreenhouseID,
		RuleID:       rule.ID,
		RuleVersion:  rule.Version,
		Moisture:     r.SoilMoisture,
		TempC:        r.TempC,
		DecidedAt:    s.clock.Now(),
	}
	switch {
	case r.SoilMoisture < rule.SoilMoistureMin:
		v.Action = ActionIrrigate
		v.Reason = "soil moisture below threshold"
	case r.TempC > rule.TempMax:
		v.Action = ActionVentilate
		v.Reason = "temperature above threshold"
	default:
		v.Action = ActionNone
		v.Reason = "within thresholds"
	}
	if v.Action == ActionIrrigate {
		if _, err := s.devices.Execute(r.GreenhouseID, s.valveFor(r.GreenhouseID), device.ActionOpen); err != nil {
			return Verdict{}, err
		}
	}
	if v.Action == ActionVentilate {
		if _, err := s.devices.Execute(r.GreenhouseID, s.fanFor(r.GreenhouseID), device.ActionOn); err != nil {
			return Verdict{}, err
		}
	}
	return v, nil
}

// Evaluate evaluates a manual reading and persists the verdict.
func (s *Service) Evaluate(req EvaluateRequest) (Verdict, error) {
	r := climate.Reading{
		GreenhouseID: req.GreenhouseID,
		SoilMoisture: req.Moisture,
		TempC:        req.TempC,
	}
	v, err := s.Check(r)
	if err != nil {
		return Verdict{}, err
	}
	if err := s.SaveVerdict(v); err != nil {
		return Verdict{}, err
	}
	return v, nil
}

// valveFor resolves the default irrigation valve of a greenhouse.
func (s *Service) valveFor(greenhouseID string) string {
	actuators, err := s.devices.ListActuators(greenhouseID)
	if err != nil {
		return ""
	}
	for _, a := range actuators {
		if a.Kind == "valve" {
			return a.ID
		}
	}
	return ""
}

// fanFor resolves the default ventilation fan of a greenhouse.
func (s *Service) fanFor(greenhouseID string) string {
	actuators, err := s.devices.ListActuators(greenhouseID)
	if err != nil {
		return ""
	}
	for _, a := range actuators {
		if a.Kind == "fan" {
			return a.ID
		}
	}
	return ""
}

// BuildSchedule plans the evaluation slots of one greenhouse for a day.
func (s *Service) BuildSchedule(greenhouseID string, slots int) ([]ScheduleItem, error) {
	rule, err := s.CurrentRule(greenhouseID)
	if err != nil {
		return nil, err
	}
	out := make([]ScheduleItem, 0, slots)
	for i := 0; i < slots; i++ {
		out = append(out, ScheduleItem{
			GreenhouseID: greenhouseID,
			Slot:         fmt.Sprintf("slot-%02d", i+1),
			StartsAt:     s.clock.Now().Add(time.Duration(i) * time.Hour),
			RuleVersion:  rule.Version,
		})
	}
	return out, nil
}
