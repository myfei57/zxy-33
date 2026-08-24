package audit

import (
	"sort"

	"farmctl/internal/store"
)

// List returns the most recent events for a greenhouse, newest first.
func (s *Service) List(greenhouseID string, limit int) ([]Event, error) {
	events := []Event{}
	err := store.ReadLogLines(s.LogPath(), func(line []byte) error {
		ev, err := decodeEvent(line)
		if err != nil {
			return err
		}
		if greenhouseID != "" && ev.GreenhouseID != greenhouseID {
			return nil
		}
		events = append(events, ev)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(events, func(i, j int) bool { return events[i].At.After(events[j].At) })
	if limit > 0 && len(events) > limit {
		events = events[:limit]
	}
	return events, nil
}

// CountSuccess returns how many success events match a type in the log.
func (s *Service) CountSuccess(greenhouseID, eventType string) (int, error) {
	events, err := s.List(greenhouseID, 0)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, ev := range events {
		if ev.Success && (eventType == "" || ev.Type == eventType) {
			count++
		}
	}
	return count, nil
}
