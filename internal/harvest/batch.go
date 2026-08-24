package harvest

import (
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"

	"farmctl/internal/store"
)

// Create registers a new harvest batch without storing it.
func (s *Service) Create(greenhouseID, crop, variety string, weightKG float64, pickedAt time.Time) (Batch, error) {
	if greenhouseID == "" || crop == "" || weightKG <= 0 {
		return Batch{}, fmt.Errorf("greenhouse, crop and positive weight are required")
	}
	b := Batch{
		ID:           uuid.NewString(),
		GreenhouseID: greenhouseID,
		Crop:         crop,
		Variety:      variety,
		WeightKG:     weightKG,
		PickedAt:     pickedAt,
		Stored:       false,
		FileName:     "batch.json",
	}
	return b, nil
}

// Store persists the batch file first and only then marks the batch stored.
// The downloadable batch file must be durably on disk before the stored
// status marker is persisted, otherwise readers observe Stored=true while
// the file is still absent or empty.
func (s *Service) Store(b Batch) (Batch, error) {
	if b.ID == "" {
		return Batch{}, fmt.Errorf("batch id is required")
	}
	b.Stored = true
	b.StoredAt = s.clock.Now()
	// 1. Write the downloadable batch file first. If this fails, no stored
	//    marker is persisted, so the batch never appears stored.
	if err := s.WriteBatchFile(b); err != nil {
		return Batch{}, err
	}
	// 2. Only once the file is confirmed on disk do we persist the batch
	//    marker that flips the stored status readers (and the page) observe.
	if err := s.SaveBatch(b); err != nil {
		return Batch{}, err
	}
	return b, nil
}

// ListBatches returns the batches of a greenhouse.
func (s *Service) ListBatches(greenhouseID string) ([]Batch, error) {
	names, err := store.ListFiles(s.store.Join("harvest", "batches"), ".json")
	if err != nil {
		return nil, err
	}
	out := make([]Batch, 0, len(names))
	for _, id := range names {
		b, err := s.LoadBatch(id)
		if err != nil {
			continue
		}
		if greenhouseID != "" && b.GreenhouseID != greenhouseID {
			continue
		}
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PickedAt.After(out[j].PickedAt) })
	return out, nil
}
