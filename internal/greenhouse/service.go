package greenhouse

import (
	"farmctl/internal/clock"
	"farmctl/internal/store"
)

// Service registers greenhouses, manages their state and lists them.
type Service struct {
	store    *store.Root
	clock    clock.Clock
	snapshot map[string]Greenhouse
}

// New builds a greenhouse service and loads the fleet snapshot.
func New(root *store.Root, clk clock.Clock) (*Service, error) {
	s := &Service{
		store:    root,
		clock:    clk,
		snapshot: map[string]Greenhouse{},
	}
	if err := s.Refresh(); err != nil {
		return nil, err
	}
	return s, nil
}

// GreenhousePath returns the persisted location of a greenhouse.
func (s *Service) GreenhousePath(id string) string {
	return s.store.Join("greenhouses", id+".json")
}

// DevicePath returns the persisted location of a greenhouse device.
func (s *Service) DevicePath(id string) string {
	return s.store.Join("greenhouses", "devices", id+".json")
}

// Save persists the greenhouse record.
func (s *Service) Save(g Greenhouse) error {
	return store.WriteJSONAtomic(s.GreenhousePath(g.ID), g)
}

// Load reads the greenhouse record from durable storage.
func (s *Service) Load(id string) (Greenhouse, error) {
	var g Greenhouse
	if err := store.ReadJSON(s.GreenhousePath(id), &g); err != nil {
		return Greenhouse{}, err
	}
	return g, nil
}

// Refresh reloads the in-memory snapshot from durable storage.
func (s *Service) Refresh() error {
	all, err := s.List("")
	if err != nil {
		return err
	}
	next := make(map[string]Greenhouse, len(all))
	for _, g := range all {
		next[g.ID] = g
	}
	s.snapshot = next
	return nil
}
