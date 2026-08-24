package greenhouse

import (
	"fmt"
	"sort"

	"github.com/google/uuid"

	"farmctl/internal/store"
)

// AttachDevice registers a device under a greenhouse.
func (s *Service) AttachDevice(greenhouseID, kind, label string) (Device, error) {
	if _, err := s.Load(greenhouseID); err != nil {
		return Device{}, err
	}
	if kind == "" || label == "" {
		return Device{}, fmt.Errorf("device kind and label are required")
	}
	d := Device{
		ID:           uuid.NewString(),
		GreenhouseID: greenhouseID,
		Kind:         kind,
		Label:        label,
		State:        "closed",
		UpdatedAt:    s.clock.Now(),
	}
	if err := store.WriteJSONAtomic(s.DevicePath(d.ID), d); err != nil {
		return Device{}, err
	}
	return d, nil
}

// ListDevices returns the devices attached to a greenhouse.
func (s *Service) ListDevices(greenhouseID string) ([]Device, error) {
	names, err := store.ListFiles(s.store.Join("greenhouses", "devices"), ".json")
	if err != nil {
		return nil, err
	}
	out := make([]Device, 0, len(names))
	for _, id := range names {
		var d Device
		if err := store.ReadJSON(s.DevicePath(id), &d); err != nil {
			continue
		}
		if d.GreenhouseID != greenhouseID {
			continue
		}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return out, nil
}

// SetDeviceState updates the local device flag kept by the greenhouse.
func (s *Service) SetDeviceState(deviceID, state string) (Device, error) {
	var d Device
	if err := store.ReadJSON(s.DevicePath(deviceID), &d); err != nil {
		return Device{}, err
	}
	d.State = state
	d.UpdatedAt = s.clock.Now()
	if err := store.WriteJSONAtomic(s.DevicePath(d.ID), d); err != nil {
		return Device{}, err
	}
	return d, nil
}
