package audit

import (
	"farmctl/internal/clock"
	"farmctl/internal/store"
)

// Service persists and queries the audit trail.
type Service struct {
	store *store.Root
	clock clock.Clock
}

// New returns an audit service backed by root.
func New(root *store.Root, clk clock.Clock) *Service {
	return &Service{store: root, clock: clk}
}

// LogPath returns the append-only audit log location.
func (s *Service) LogPath() string {
	return s.store.Join("audit", "events.jsonl")
}

func (s *Service) appendEvent(ev Event) error {
	return store.AppendLog(s.LogPath(), ev)
}
