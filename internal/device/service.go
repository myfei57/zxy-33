package device

import (
	"fmt"
	"sort"

	"github.com/google/uuid"

	"farmctl/internal/clock"
	"farmctl/internal/store"
)

// Service registers actuators and executes durable control commands.
type Service struct {
	store *store.Root
	clock clock.Clock
}

// New returns a device service backed by root.
func New(root *store.Root, clk clock.Clock) *Service {
	return &Service{store: root, clock: clk}
}

// ActuatorPath returns the persisted location of an actuator.
func (s *Service) ActuatorPath(id string) string {
	return s.store.Join("devices", "actuators", id+".json")
}

// RecordPath returns the persisted location of an execution record.
func (s *Service) RecordPath(id string) string {
	return s.store.Join("devices", "records", id+".json")
}

// RegisterActuator persists a control device.
func (s *Service) RegisterActuator(a Actuator) error {
	if a.ID == "" || a.GreenhouseID == "" || a.Kind == "" {
		return fmt.Errorf("actuator id, greenhouse and kind are required")
	}
	if a.State == "" {
		a.State = "closed"
	}
	a.UpdatedAt = s.clock.Now()
	return store.WriteJSONAtomic(s.ActuatorPath(a.ID), a)
}

// LoadActuator reads an actuator record.
func (s *Service) LoadActuator(id string) (Actuator, error) {
	var a Actuator
	if err := store.ReadJSON(s.ActuatorPath(id), &a); err != nil {
		return Actuator{}, err
	}
	return a, nil
}

// ListActuators returns the actuators of a greenhouse ordered by label.
func (s *Service) ListActuators(greenhouseID string) ([]Actuator, error) {
	names, err := store.ListFiles(s.store.Join("devices", "actuators"), ".json")
	if err != nil {
		return nil, err
	}
	out := make([]Actuator, 0, len(names))
	for _, id := range names {
		a, err := s.LoadActuator(id)
		if err != nil {
			continue
		}
		if a.GreenhouseID != greenhouseID {
			continue
		}
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return out, nil
}

// Execute runs one command against an actuator and persists the result.
func (s *Service) Execute(greenhouseID, deviceID string, action Action) (ExecutionRecord, error) {
	a, err := s.LoadActuator(deviceID)
	if err != nil {
		return ExecutionRecord{}, err
	}
	if a.GreenhouseID != greenhouseID {
		return ExecutionRecord{}, fmt.Errorf("device %s does not belong to greenhouse %s", deviceID, greenhouseID)
	}
	next, err := s.apply(a, action)
	if err != nil {
		return ExecutionRecord{}, err
	}
	next.UpdatedAt = s.clock.Now()
	if err := store.WriteJSONAtomic(s.ActuatorPath(next.ID), next); err != nil {
		return ExecutionRecord{}, err
	}
	rec := ExecutionRecord{
		ID:           uuid.NewString(),
		GreenhouseID: greenhouseID,
		DeviceID:     deviceID,
		Action:       action,
		Result:       "ok",
		ExecutedAt:   s.clock.Now(),
	}
	if err := store.WriteJSONAtomic(s.RecordPath(rec.ID), rec); err != nil {
		return ExecutionRecord{}, err
	}
	return rec, nil
}

// ListRecords returns execution records for a greenhouse.
func (s *Service) ListRecords(greenhouseID string) ([]ExecutionRecord, error) {
	names, err := store.ListFiles(s.store.Join("devices", "records"), ".json")
	if err != nil {
		return nil, err
	}
	out := make([]ExecutionRecord, 0, len(names))
	for _, id := range names {
		var rec ExecutionRecord
		if err := store.ReadJSON(s.RecordPath(id), &rec); err != nil {
			continue
		}
		if rec.GreenhouseID != greenhouseID {
			continue
		}
		out = append(out, rec)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ExecutedAt.After(out[j].ExecutedAt) })
	return out, nil
}
