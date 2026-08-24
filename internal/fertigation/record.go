package fertigation

import (
	"github.com/google/uuid"

	"farmctl/internal/store"
)

// WriteConfirm durably persists a notice confirmation.
func (s *Service) WriteConfirm(c ConfirmRecord) error {
	if c.ID == "" {
		c.ID = uuid.NewString()
	}
	return store.WriteJSONAtomic(s.ConfirmPath(c.NoticeID), c)
}

// LoadConfirm reads the confirmation record of a notice.
func (s *Service) LoadConfirm(noticeID string) (ConfirmRecord, error) {
	var c ConfirmRecord
	if err := store.ReadJSON(s.ConfirmPath(noticeID), &c); err != nil {
		return ConfirmRecord{}, err
	}
	return c, nil
}

// Confirmed reports whether a notice already has a durable confirmation.
func (s *Service) Confirmed(noticeID string) (bool, error) {
	_, err := s.LoadConfirm(noticeID)
	if err != nil {
		if err == store.ErrNotFound {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// ConfirmNotice records the confirmation of a notice and updates its status.
func (s *Service) ConfirmNotice(noticeID string) (ConfirmRecord, error) {
	n, err := s.LoadNotice(noticeID)
	if err != nil {
		return ConfirmRecord{}, err
	}
	c := ConfirmRecord{
		NoticeID:    noticeID,
		JobID:       n.JobID,
		ConfirmedAt: s.clock.Now(),
	}
	if err := s.WriteConfirm(c); err != nil {
		return ConfirmRecord{}, err
	}
	n.Status = "confirmed"
	if err := store.WriteJSONAtomic(s.NoticePath(n.ID), n); err != nil {
		return ConfirmRecord{}, err
	}
	return c, nil
}
