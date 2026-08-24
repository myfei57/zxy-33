package report

import "farmctl/internal/store"

// BuildWeekly generates and persists the weekly report of a window.
func (s *Service) BuildWeekly(windowID string) (WeeklyReport, error) {
	w, err := s.climate.LoadWindow(windowID)
	if err != nil {
		return WeeklyReport{}, err
	}
	sum, err := s.climate.LoadSummary(windowID)
	if err != nil {
		if err != store.ErrNotFound {
			return WeeklyReport{}, err
		}
		sum, err = s.climate.Aggregate(w.GreenhouseID, w.Period)
		if err != nil {
			return WeeklyReport{}, err
		}
	}
	r := WeeklyReport{
		WindowID:     windowID,
		GreenhouseID: w.GreenhouseID,
		Period:       w.Period,
		Summary:      sum,
		GeneratedAt:  s.clock.Now(),
	}
	if err := store.WriteJSONAtomic(s.ReportPath(windowID), r); err != nil {
		return WeeklyReport{}, err
	}
	return r, nil
}
