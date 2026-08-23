package report

import (
	"farmctl/internal/climate"
	"farmctl/internal/clock"
	"farmctl/internal/store"
)

// Service generates weekly environment reports from climate summaries.
type Service struct {
	store   *store.Root
	clock   clock.Clock
	climate *climate.Service
}

// New returns a report service backed by root.
func New(root *store.Root, clk clock.Clock, cl *climate.Service) *Service {
	return &Service{store: root, clock: clk, climate: cl}
}

// ReportPath returns the persisted location of a weekly report.
func (s *Service) ReportPath(windowID string) string {
	return s.store.Join("reports", "weekly", windowID+".json")
}

// LoadReport reads a generated weekly report.
func (s *Service) LoadReport(windowID string) (WeeklyReport, error) {
	var r WeeklyReport
	if err := store.ReadJSON(s.ReportPath(windowID), &r); err != nil {
		return WeeklyReport{}, err
	}
	return r, nil
}
