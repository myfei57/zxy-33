package climate

import (
	"fmt"

	"farmctl/internal/audit"
	"farmctl/internal/store"
)

// Append persists one reading and then advances the sampling cursor. The
// sensor quota is checked before anything is written so an over-capacity
// reading is rejected before it touches disk; the audit success event is
// recorded only after the reading is durable.
func (s *Service) Append(r Reading) error {
	if err := s.quota.Check(r.GreenhouseID, 1); err != nil {
		return err
	}
	if err := s.writeReading(r); err != nil {
		return err
	}
	if err := s.Advance(r.GreenhouseID, r.Seq); err != nil {
		return err
	}
	return s.audit.RecordSuccess(audit.Event{
		ID:           fmt.Sprintf("sample-%s", r.ID),
		Type:         "sample_collected",
		EntityID:     r.ID,
		GreenhouseID: r.GreenhouseID,
		Message:      fmt.Sprintf("reading seq %d collected", r.Seq),
		At:           s.clock.Now(),
	})
}

func (s *Service) writeReading(r Reading) error {
	return store.WriteJSONAtomic(s.ReadingPath(r.GreenhouseID, r.Seq), r)
}

// LoadReading reads one reading from durable storage.
func (s *Service) LoadReading(greenhouseID string, seq int) (Reading, error) {
	var r Reading
	if err := store.ReadJSON(s.ReadingPath(greenhouseID, seq), &r); err != nil {
		return Reading{}, err
	}
	return r, nil
}

// ListReadings returns all readings of a greenhouse ordered by sequence.
func (s *Service) ListReadings(greenhouseID string) ([]Reading, error) {
	names, err := store.ListFiles(s.store.Join("climate", "readings", greenhouseID), ".json")
	if err != nil {
		return nil, err
	}
	out := make([]Reading, 0, len(names))
	for _, name := range names {
		var seq int
		if _, err := fmt.Sscanf(name, "%d", &seq); err != nil {
			continue
		}
		r, err := s.LoadReading(greenhouseID, seq)
		if err != nil {
			continue
		}
		out = append(out, r)
	}
	return out, nil
}
