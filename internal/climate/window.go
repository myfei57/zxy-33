package climate

import (
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"

	"farmctl/internal/store"
)

// WindowPath returns the persisted location of one statistics window.
func (s *Service) WindowPath(id string) string {
	return s.store.Join("climate", "windows", id+".json")
}

// OpenWindow creates a statistics window in the open state.
func (s *Service) OpenWindow(greenhouseID, period string, start, end time.Time) (Window, error) {
	if greenhouseID == "" || period == "" {
		return Window{}, fmt.Errorf("greenhouse and period are required")
	}
	w := Window{
		ID:           uuid.NewString(),
		GreenhouseID: greenhouseID,
		Period:       period,
		Start:        start,
		End:          end,
		State:        WindowOpen,
	}
	if err := store.WriteJSONAtomic(s.WindowPath(w.ID), w); err != nil {
		return Window{}, err
	}
	return w, nil
}

// CloseWindow closes a statistics window only after its summary is durable.
func (s *Service) CloseWindow(winID string) error {
	w, err := s.LoadWindow(winID)
	if err != nil {
		return err
	}
	if w.State == WindowClosed {
		return nil
	}
	if err := s.markClosed(w); err != nil {
		return err
	}
	sum, err := s.BuildSummary(w)
	if err != nil {
		return err
	}
	return s.WriteSummary(sum)
}

func (s *Service) markClosed(w Window) error {
	w.State = WindowClosed
	w.ClosedAt = s.clock.Now()
	return store.WriteJSONAtomic(s.WindowPath(w.ID), w)
}

// LoadWindow reads one statistics window.
func (s *Service) LoadWindow(id string) (Window, error) {
	var w Window
	if err := store.ReadJSON(s.WindowPath(id), &w); err != nil {
		return Window{}, err
	}
	return w, nil
}

// ListWindows returns the statistics windows of a greenhouse.
func (s *Service) ListWindows(greenhouseID string) ([]Window, error) {
	names, err := store.ListFiles(s.store.Join("climate", "windows"), ".json")
	if err != nil {
		return nil, err
	}
	out := make([]Window, 0, len(names))
	for _, id := range names {
		w, err := s.LoadWindow(id)
		if err != nil {
			continue
		}
		if w.GreenhouseID != greenhouseID {
			continue
		}
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start.Before(out[j].Start) })
	return out, nil
}
