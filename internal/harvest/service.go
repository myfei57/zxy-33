package harvest

import (
	"farmctl/internal/clock"
	"farmctl/internal/store"
)

// Service registers harvest batches, durably stores batch files and tracks
// greenhouse inventory.
type Service struct {
	store *store.Root
	clock clock.Clock
}

// New returns a harvest service backed by root.
func New(root *store.Root, clk clock.Clock) *Service {
	return &Service{store: root, clock: clk}
}

// BatchPath returns the persisted location of a batch marker.
func (s *Service) BatchPath(id string) string {
	return s.store.Join("harvest", "batches", id+".json")
}

// InventoryPath returns the persisted location of an inventory record.
func (s *Service) InventoryPath(greenhouseID, crop string) string {
	return s.store.Join("harvest", "inventory", greenhouseID, crop+".json")
}

// SaveBatch persists the batch marker.
func (s *Service) SaveBatch(b Batch) error {
	return store.WriteJSONAtomic(s.BatchPath(b.ID), b)
}

// LoadBatch reads the batch marker.
func (s *Service) LoadBatch(id string) (Batch, error) {
	var b Batch
	if err := store.ReadJSON(s.BatchPath(id), &b); err != nil {
		return Batch{}, err
	}
	return b, nil
}
