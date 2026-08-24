package climate

import (
	"farmctl/internal/store"
)

// CursorPath returns the persisted location of the sampling cursor.
func (s *Service) CursorPath(greenhouseID string) string {
	return s.store.Join("climate", "cursor", greenhouseID+".json")
}

// CursorPosition returns the durable sampling position of a greenhouse.
func (s *Service) CursorPosition(greenhouseID string) (Cursor, error) {
	var c Cursor
	if err := store.ReadJSON(s.CursorPath(greenhouseID), &c); err != nil {
		if err == store.ErrNotFound {
			return Cursor{GreenhouseID: greenhouseID}, nil
		}
		return Cursor{}, err
	}
	return c, nil
}

// Next returns the next sampling sequence without advancing the cursor.
func (s *Service) Next(greenhouseID string) (int, error) {
	c, err := s.CursorPosition(greenhouseID)
	if err != nil {
		return 0, err
	}
	return c.Position + 1, nil
}

// Advance durably moves the sampling cursor to seq.
func (s *Service) Advance(greenhouseID string, seq int) error {
	c := Cursor{
		GreenhouseID: greenhouseID,
		Position:     seq,
		UpdatedAt:    s.clock.Now(),
	}
	return store.WriteJSONAtomic(s.CursorPath(greenhouseID), c)
}
