package climate

import (
	"farmctl/internal/store"
)

// SummaryPath returns the persisted location of one window summary.
func (s *Service) SummaryPath(windowID string) string {
	return s.store.Join("climate", "summaries", windowID+".json")
}

// WriteSummary durably persists a window summary.
func (s *Service) WriteSummary(sum Summary) error {
	sum.SummarizedAt = s.clock.Now()
	return store.WriteJSONAtomic(s.SummaryPath(sum.WindowID), sum)
}

// LoadSummary reads one window summary.
func (s *Service) LoadSummary(windowID string) (Summary, error) {
	var sum Summary
	if err := store.ReadJSON(s.SummaryPath(windowID), &sum); err != nil {
		return Summary{}, err
	}
	return sum, nil
}

// BuildSummary aggregates the readings inside a window into a durable summary.
func (s *Service) BuildSummary(w Window) (Summary, error) {
	readings, err := s.ListReadings(w.GreenhouseID)
	if err != nil {
		return Summary{}, err
	}
	sum := Summary{
		WindowID:     w.ID,
		GreenhouseID: w.GreenhouseID,
		Period:       w.Period,
	}
	count := 0
	for _, r := range readings {
		if r.CollectedAt.Before(w.Start) || !r.CollectedAt.Before(w.End) {
			continue
		}
		if count == 0 {
			sum.MinTemp = r.TempC
			sum.MaxTemp = r.TempC
		}
		sum.AvgTemp += r.TempC
		sum.AvgHumidity += r.Humidity
		sum.AvgMoisture += r.SoilMoisture
		if r.TempC < sum.MinTemp {
			sum.MinTemp = r.TempC
		}
		if r.TempC > sum.MaxTemp {
			sum.MaxTemp = r.TempC
		}
		count++
	}
	if count > 0 {
		sum.AvgTemp /= float64(count)
		sum.AvgHumidity /= float64(count)
		sum.AvgMoisture /= float64(count)
	}
	sum.ReadingCount = count
	return sum, nil
}

// Aggregate builds and persists the summary for the newest window of a
// greenhouse without changing the window state.
func (s *Service) Aggregate(greenhouseID, period string) (Summary, error) {
	windows, err := s.ListWindows(greenhouseID)
	if err != nil {
		return Summary{}, err
	}
	var target *Window
	for i := range windows {
		if windows[i].Period == period {
			target = &windows[i]
			break
		}
	}
	if target == nil {
		return Summary{}, store.ErrNotFound
	}
	sum, err := s.BuildSummary(*target)
	if err != nil {
		return Summary{}, err
	}
	if err := s.WriteSummary(sum); err != nil {
		return Summary{}, err
	}
	return sum, nil
}
