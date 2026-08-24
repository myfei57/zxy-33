package fertigation

import (
	"farmctl/internal/clock"
	"farmctl/internal/store"
)

// Service plans fertigation jobs, delivers notices and tracks confirmations.
type Service struct {
	store *store.Root
	clock clock.Clock
}

// New returns a fertigation service backed by root.
func New(root *store.Root, clk clock.Clock) *Service {
	return &Service{store: root, clock: clk}
}

// JobPath returns the persisted location of a job.
func (s *Service) JobPath(id string) string {
	return s.store.Join("fertigation", "jobs", id+".json")
}

// NoticePath returns the persisted location of a notice.
func (s *Service) NoticePath(id string) string {
	return s.store.Join("fertigation", "notices", id+".json")
}

// ConfirmPath returns the persisted location of a confirmation record.
func (s *Service) ConfirmPath(noticeID string) string {
	return s.store.Join("fertigation", "confirms", noticeID+".json")
}
