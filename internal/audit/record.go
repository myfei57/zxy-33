package audit

import "encoding/json"

// RecordSuccess persists a successful operation event.
func (s *Service) RecordSuccess(ev Event) error {
	ev.Success = true
	return s.appendEvent(ev)
}

// RecordFailure persists a failed operation event.
func (s *Service) RecordFailure(ev Event) error {
	ev.Success = false
	return s.appendEvent(ev)
}

// decodeEvent is used by the query reader to unmarshal log lines.
func decodeEvent(line []byte) (Event, error) {
	var ev Event
	if err := json.Unmarshal(line, &ev); err != nil {
		return Event{}, err
	}
	return ev, nil
}
