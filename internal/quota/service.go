package quota

import (
	"farmctl/internal/clock"
	"farmctl/internal/store"
)

// Service checks and tracks the sensor capacity of greenhouses.
type Service struct {
	store *store.Root
	clock clock.Clock
}

// New returns a quota service backed by root.
func New(root *store.Root, clk clock.Clock) *Service {
	return &Service{store: root, clock: clk}
}

// ConfigPath returns the persisted quota config location for a greenhouse.
func (s *Service) ConfigPath(greenhouseID string) string {
	return s.store.Join("quota", "config", greenhouseID+".json")
}

// UsagePath returns the persisted usage location for a greenhouse.
func (s *Service) UsagePath(greenhouseID string) string {
	return s.store.Join("quota", "usage", greenhouseID+".json")
}

func (s *Service) loadConfig(greenhouseID string) (Config, error) {
	var c Config
	if err := store.ReadJSON(s.ConfigPath(greenhouseID), &c); err != nil {
		return Config{}, err
	}
	return c, nil
}

func (s *Service) loadUsage(greenhouseID string) (Usage, error) {
	var u Usage
	if err := store.ReadJSON(s.UsagePath(greenhouseID), &u); err != nil {
		if err == store.ErrNotFound {
			return Usage{GreenhouseID: greenhouseID}, nil
		}
		return Usage{}, err
	}
	return u, nil
}

func (s *Service) saveUsage(u Usage) error {
	u.UpdatedAt = s.clock.Now()
	return store.WriteJSONAtomic(s.UsagePath(u.GreenhouseID), u)
}
