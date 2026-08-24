package greenhouse

import (
	"os"
	"sort"
	"strings"
)

// Current returns the greenhouse with its live state from durable storage.
func (s *Service) Current(id string) (Greenhouse, error) {
	return s.Load(id)
}

// List returns greenhouses for a zone (all zones when zoneID is empty).
func (s *Service) List(zoneID string) ([]Greenhouse, error) {
	entries, err := os.ReadDir(s.store.Join("greenhouses"))
	if err != nil {
		if os.IsNotExist(err) {
			return []Greenhouse{}, nil
		}
		return nil, err
	}
	out := []Greenhouse{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".json")
		g, err := s.Load(id)
		if err != nil {
			continue
		}
		if zoneID != "" && g.ZoneID != zoneID {
			continue
		}
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Snapshot returns the in-memory greenhouse snapshot used by the overview page.
func (s *Service) Snapshot() []Greenhouse {
	out := make([]Greenhouse, 0, len(s.snapshot))
	for _, g := range s.snapshot {
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
