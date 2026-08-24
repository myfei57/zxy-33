package climate

import (
	"farmctl/internal/store"
)

// DeviceRecordPath returns the persisted location of one device record.
func (s *Service) DeviceRecordPath(greenhouseID, id string) string {
	return s.store.Join("climate", "records", greenhouseID, id+".json")
}

// RecordDevice durably persists a greenhouse device record.
func (s *Service) RecordDevice(rec DeviceRecord) error {
	if rec.ID == "" || rec.GreenhouseID == "" {
		return store.ErrNotFound
	}
	return store.WriteJSONAtomic(s.DeviceRecordPath(rec.GreenhouseID, rec.ID), rec)
}

// LoadDeviceRecord reads one device record.
func (s *Service) LoadDeviceRecord(greenhouseID, id string) (DeviceRecord, error) {
	var rec DeviceRecord
	if err := store.ReadJSON(s.DeviceRecordPath(greenhouseID, id), &rec); err != nil {
		return DeviceRecord{}, err
	}
	return rec, nil
}

// ListDeviceRecords returns the device records of a greenhouse.
func (s *Service) ListDeviceRecords(greenhouseID string) ([]DeviceRecord, error) {
	names, err := store.ListFiles(s.store.Join("climate", "records", greenhouseID), ".json")
	if err != nil {
		return nil, err
	}
	out := make([]DeviceRecord, 0, len(names))
	for _, id := range names {
		rec, err := s.LoadDeviceRecord(greenhouseID, id)
		if err != nil {
			continue
		}
		out = append(out, rec)
	}
	return out, nil
}
