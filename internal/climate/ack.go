package climate

import (
	"farmctl/internal/store"
)

// AckPath returns the persisted location of one segment acknowledgment.
func (s *Service) AckPath(greenhouseID, segment string) string {
	return s.store.Join("climate", "acks", greenhouseID, segment+".json")
}

// WriteAck durably persists a segment acknowledgment.
func (s *Service) WriteAck(a Ack) error {
	if a.ID == "" {
		a.ID = a.Segment
	}
	return store.WriteJSONAtomic(s.AckPath(a.GreenhouseID, a.Segment), a)
}

// LoadAck reads one segment acknowledgment.
func (s *Service) LoadAck(greenhouseID, segment string) (Ack, error) {
	var a Ack
	if err := store.ReadJSON(s.AckPath(greenhouseID, segment), &a); err != nil {
		return Ack{}, err
	}
	return a, nil
}

// ListAcks returns the acknowledgments of a greenhouse.
func (s *Service) ListAcks(greenhouseID string) ([]Ack, error) {
	names, err := store.ListFiles(s.store.Join("climate", "acks", greenhouseID), ".json")
	if err != nil {
		return nil, err
	}
	out := make([]Ack, 0, len(names))
	for _, segment := range names {
		a, err := s.LoadAck(greenhouseID, segment)
		if err != nil {
			continue
		}
		out = append(out, a)
	}
	return out, nil
}
