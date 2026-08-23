package ns

import (
	"fmt"
	"sort"
	"strings"

	"farmctl/internal/store"
)

// RegisterZone persists a new zone under a park.
func (s *Service) RegisterZone(z Zone) error {
	if z.ID == "" || z.ParkID == "" || z.Name == "" {
		return fmt.Errorf("zone id, park and name are required")
	}
	if z.CreatedAt.IsZero() {
		z.CreatedAt = s.clock.Now()
	}
	return s.SaveZone(z)
}

// SaveZone persists a zone record.
func (s *Service) SaveZone(z Zone) error {
	return store.WriteJSONAtomic(s.ZonePath(z.ID), z)
}

// LoadZone reads a zone record.
func (s *Service) LoadZone(id string) (Zone, error) {
	var z Zone
	if err := store.ReadJSON(s.ZonePath(id), &z); err != nil {
		return Zone{}, err
	}
	return z, nil
}

// ListZones returns zones of a park ordered by name.
func (s *Service) ListZones(parkID string) ([]Zone, error) {
	names, err := store.ListFiles(s.store.Join("zones"), ".json")
	if err != nil {
		return nil, err
	}
	out := make([]Zone, 0, len(names))
	for _, id := range names {
		z, err := s.LoadZone(id)
		if err != nil {
			continue
		}
		if parkID != "" && z.ParkID != parkID {
			continue
		}
		out = append(out, z)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// AssignGreenhouse adds a greenhouse to a zone's membership list.
func (s *Service) AssignGreenhouse(zoneID, greenhouseID string) error {
	z, err := s.LoadZone(zoneID)
	if err != nil {
		return err
	}
	for _, id := range z.Greenhouses {
		if id == greenhouseID {
			return nil
		}
	}
	z.Greenhouses = append(z.Greenhouses, greenhouseID)
	return s.SaveZone(z)
}

// RemoveGreenhouse drops a greenhouse from a zone's membership list.
func (s *Service) RemoveGreenhouse(zoneID, greenhouseID string) error {
	z, err := s.LoadZone(zoneID)
	if err != nil {
		return err
	}
	next := make([]string, 0, len(z.Greenhouses))
	for _, id := range z.Greenhouses {
		if id == greenhouseID {
			continue
		}
		next = append(next, id)
	}
	z.Greenhouses = next
	return s.SaveZone(z)
}

// HasGreenhouse reports whether the zone already lists the greenhouse.
func (s *Service) HasGreenhouse(zoneID, greenhouseID string) (bool, error) {
	z, err := s.LoadZone(zoneID)
	if err != nil {
		return false, err
	}
	for _, id := range z.Greenhouses {
		if strings.EqualFold(id, greenhouseID) {
			return true, nil
		}
	}
	return false, nil
}
