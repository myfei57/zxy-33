package quota

// Add increments the occupied sensor count by delta.
func (s *Service) Add(greenhouseID string, delta int) error {
	usage, err := s.loadUsage(greenhouseID)
	if err != nil {
		return err
	}
	usage.Current += delta
	if usage.Current < 0 {
		usage.Current = 0
	}
	return s.saveUsage(usage)
}

// Current returns the live sensor usage for a greenhouse.
func (s *Service) Current(greenhouseID string) (int, error) {
	usage, err := s.loadUsage(greenhouseID)
	if err != nil {
		return 0, err
	}
	return usage.Current, nil
}
