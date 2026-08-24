package climate

import (
	"farmctl/internal/audit"
	"farmctl/internal/clock"
	"farmctl/internal/quota"
	"farmctl/internal/store"
)

// Service collects environment readings, advances cursors, publishes control
// rules and aggregates statistics windows.
type Service struct {
	store *store.Root
	clock clock.Clock
	quota *quota.Service
	audit *audit.Service
}

// New returns a climate service backed by root.
func New(root *store.Root, clk clock.Clock, q *quota.Service, a *audit.Service) *Service {
	return &Service{store: root, clock: clk, quota: q, audit: a}
}
