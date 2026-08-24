package greenhouse

import (
	"fmt"

	"github.com/google/uuid"
)

// Register adds a greenhouse in auto state and persists it.
func (s *Service) Register(name, model, parkID, zoneID string, capacitySQM, sensorCount int) (Greenhouse, error) {
	if name == "" || parkID == "" || zoneID == "" {
		return Greenhouse{}, fmt.Errorf("greenhouse name, park and zone are required")
	}
	g := Greenhouse{
		ID:          uuid.NewString(),
		ParkID:      parkID,
		ZoneID:      zoneID,
		Name:        name,
		Model:       model,
		State:       StateAuto,
		CapacitySQM: capacitySQM,
		SensorCount: sensorCount,
		UpdatedAt:   s.clock.Now(),
		CreatedAt:   s.clock.Now(),
	}
	if err := s.Save(g); err != nil {
		return Greenhouse{}, err
	}
	s.snapshot[g.ID] = g
	return g, nil
}

// FindByName resolves a greenhouse by its display name.
func (s *Service) FindByName(name string) (Greenhouse, error) {
	all, err := s.List("")
	if err != nil {
		return Greenhouse{}, err
	}
	for _, g := range all {
		if g.Name == name {
			return g, nil
		}
	}
	return Greenhouse{}, fmt.Errorf("greenhouse %q not found", name)
}

// FindByZone returns the greenhouses registered inside one zone.
func (s *Service) FindByZone(zoneID string) ([]Greenhouse, error) {
	return s.List(zoneID)
}
