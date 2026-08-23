package harvest

import "farmctl/internal/store"

// BatchFilePath returns the persisted location of a batch file.
func (s *Service) BatchFilePath(id string) string {
	return s.store.Join("harvest", "files", id+".json")
}

// WriteBatchFile durably persists the full batch document.
func (s *Service) WriteBatchFile(b Batch) error {
	return store.WriteJSONAtomic(s.BatchFilePath(b.ID), b)
}

// LoadBatchFile reads the full batch document.
func (s *Service) LoadBatchFile(id string) (Batch, error) {
	var b Batch
	if err := store.ReadJSON(s.BatchFilePath(id), &b); err != nil {
		return Batch{}, err
	}
	return b, nil
}
