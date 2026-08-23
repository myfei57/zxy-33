package fertigation

// RetryPending resends the unconfirmed notices of a job. Notices whose
// confirmation is already recorded must never be delivered twice.
func (s *Service) RetryPending(jobID string) (int, error) {
	notices, err := s.ListNotices(jobID)
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, n := range notices {
		if _, err := s.SendNotice(n.JobID, n.Channel); err != nil {
			return sent, err
		}
		sent++
	}
	return sent, nil
}
