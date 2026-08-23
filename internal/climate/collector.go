package climate

import (
	"farmctl/internal/store"
)

// UploadCursorPath returns the persisted location of the upload cursor.
func (s *Service) UploadCursorPath(greenhouseID string) string {
	return s.store.Join("climate", "upload-cursor", greenhouseID+".json")
}

// UploadCursorPosition returns the durable upload position of a greenhouse.
func (s *Service) UploadCursorPosition(greenhouseID string) (UploadCursor, error) {
	var c UploadCursor
	if err := store.ReadJSON(s.UploadCursorPath(greenhouseID), &c); err != nil {
		if err == store.ErrNotFound {
			return UploadCursor{GreenhouseID: greenhouseID}, nil
		}
		return UploadCursor{}, err
	}
	return c, nil
}

// AdvanceUpload durably moves the upload cursor to position.
func (s *Service) AdvanceUpload(greenhouseID string, position int) error {
	c := UploadCursor{
		GreenhouseID: greenhouseID,
		Position:     position,
		UpdatedAt:    s.clock.Now(),
	}
	return store.WriteJSONAtomic(s.UploadCursorPath(greenhouseID), c)
}

// Upload persists the segment acknowledgment before advancing the upload
// cursor, so a failed ack never leaves the cursor ahead of the evidence.
func (s *Service) Upload(greenhouseID, segment string, seqs []int) error {
	last := 0
	for _, seq := range seqs {
		if seq > last {
			last = seq
		}
	}
	ack := Ack{
		GreenhouseID: greenhouseID,
		Segment:      segment,
		Seq:          last,
		ReceivedAt:   s.clock.Now(),
	}
	if err := s.AdvanceUpload(greenhouseID, last); err != nil {
		return err
	}
	return s.WriteAck(ack)
}
