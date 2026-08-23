package quota

import (
	"fmt"

	"farmctl/internal/store"
)

// ErrQuotaExceeded is returned when accepting delta would exceed the limit.
type ErrQuotaExceeded struct {
	GreenhouseID string
	Limit        int
	Current      int
	Delta        int
}

// Error implements error.
func (e ErrQuotaExceeded) Error() string {
	return fmt.Sprintf("greenhouse %s quota exceeded: %d + %d > %d", e.GreenhouseID, e.Current, e.Delta, e.Limit)
}

// errNoQuota means no quota config exists for the greenhouse.
var errNoQuota = fmt.Errorf("no quota config")

// Check verifies that current usage plus delta stays within the configured
// limit. It must run before any reading is persisted.
func (s *Service) Check(greenhouseID string, delta int) error {
	cfg, err := s.loadConfig(greenhouseID)
	if err != nil {
		if err == store.ErrNotFound {
			return errNoQuota
		}
		return err
	}
	usage, err := s.loadUsage(greenhouseID)
	if err != nil {
		return err
	}
	if usage.Current+delta > cfg.Limit {
		return ErrQuotaExceeded{
			GreenhouseID: greenhouseID,
			Limit:        cfg.Limit,
			Current:      usage.Current,
			Delta:        delta,
		}
	}
	return nil
}

// Configure sets the sensor capacity for a greenhouse and seeds usage from
// zero when missing.
func (s *Service) Configure(greenhouseID string, limit int) error {
	if limit < 0 {
		limit = 0
	}
	cfg := Config{
		GreenhouseID: greenhouseID,
		Limit:        limit,
		UpdatedAt:    s.clock.Now(),
	}
	if err := store.WriteJSONAtomic(s.ConfigPath(greenhouseID), cfg); err != nil {
		return err
	}
	_, err := s.loadUsage(greenhouseID)
	if err != nil {
		return s.saveUsage(Usage{GreenhouseID: greenhouseID})
	}
	return nil
}

// Limit returns the configured capacity for a greenhouse.
func (s *Service) Limit(greenhouseID string) (int, error) {
	cfg, err := s.loadConfig(greenhouseID)
	if err != nil {
		return 0, err
	}
	return cfg.Limit, nil
}
