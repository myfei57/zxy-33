package irrigation

import (
	"fmt"

	"farmctl/internal/climate"
)

// PublishRule persists a new irrigation threshold version through the climate
// rule store. The published version becomes the effective one in the store, so
// subsequent evaluations read it directly without a local cache.
func (s *Service) PublishRule(greenhouseID string, moistureMin, tempMax float64) (climate.Rule, error) {
	if greenhouseID == "" {
		return climate.Rule{}, fmt.Errorf("greenhouse is required")
	}
	rule := climate.Rule{
		ID:              fmt.Sprintf("rule-%s-%d", greenhouseID, s.nextVersion(greenhouseID)),
		GreenhouseID:    greenhouseID,
		Version:         s.nextVersion(greenhouseID),
		SoilMoistureMin: moistureMin,
		TempMax:         tempMax,
	}
	published, err := s.climate.PublishRule(rule)
	if err != nil {
		return climate.Rule{}, err
	}
	return published, nil
}

// nextVersion computes the next rule version for a greenhouse.
func (s *Service) nextVersion(greenhouseID string) int {
	rules, err := s.climate.ListRules(greenhouseID)
	if err != nil {
		return 1
	}
	version := 0
	for _, r := range rules {
		if r.Version > version {
			version = r.Version
		}
	}
	return version + 1
}

// CurrentRule returns the live effective rule through the climate store.
func (s *Service) CurrentRule(greenhouseID string) (climate.Rule, error) {
	return s.climate.CurrentRule(greenhouseID)
}
