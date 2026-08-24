package ns

import (
	"fmt"
	"sort"

	"farmctl/internal/store"
)

// RegisterPark persists a new park.
func (s *Service) RegisterPark(p Park) error {
	if p.ID == "" || p.Name == "" {
		return fmt.Errorf("park id and name are required")
	}
	if store.Exists(s.ParkPath(p.ID)) {
		return fmt.Errorf("park %s already exists", p.ID)
	}
	if p.CreatedAt.IsZero() {
		p.CreatedAt = s.clock.Now()
	}
	return s.SavePark(p)
}

// SavePark persists a park record.
func (s *Service) SavePark(p Park) error {
	return store.WriteJSONAtomic(s.ParkPath(p.ID), p)
}

// LoadPark reads a park record.
func (s *Service) LoadPark(id string) (Park, error) {
	var p Park
	if err := store.ReadJSON(s.ParkPath(id), &p); err != nil {
		return Park{}, err
	}
	return p, nil
}

// ListParks returns all parks ordered by name.
func (s *Service) ListParks() ([]Park, error) {
	names, err := store.ListFiles(s.store.Join("parks"), ".json")
	if err != nil {
		return nil, err
	}
	out := make([]Park, 0, len(names))
	for _, id := range names {
		p, err := s.LoadPark(id)
		if err != nil {
			continue
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
