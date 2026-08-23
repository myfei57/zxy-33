package fertigation

import (
	"sort"

	"github.com/google/uuid"

	"farmctl/internal/store"
)

// SendNotice delivers one operation notice and persists it.
func (s *Service) SendNotice(jobID, channel string) (Notice, error) {
	job, err := s.LoadJob(jobID)
	if err != nil {
		return Notice{}, err
	}
	if channel == "" {
		channel = "sms"
	}
	n := Notice{
		ID:           uuid.NewString(),
		JobID:        job.ID,
		GreenhouseID: job.GreenhouseID,
		Channel:      channel,
		Status:       "pending",
		SentAt:       s.clock.Now(),
	}
	if err := store.WriteJSONAtomic(s.NoticePath(n.ID), n); err != nil {
		return Notice{}, err
	}
	job.Status = "notified"
	if err := s.SaveJob(job); err != nil {
		return Notice{}, err
	}
	return n, nil
}

// LoadNotice reads a notice record.
func (s *Service) LoadNotice(id string) (Notice, error) {
	var n Notice
	if err := store.ReadJSON(s.NoticePath(id), &n); err != nil {
		return Notice{}, err
	}
	return n, nil
}

// ListNotices returns the notices of a job.
func (s *Service) ListNotices(jobID string) ([]Notice, error) {
	names, err := store.ListFiles(s.store.Join("fertigation", "notices"), ".json")
	if err != nil {
		return nil, err
	}
	out := make([]Notice, 0, len(names))
	for _, id := range names {
		n, err := s.LoadNotice(id)
		if err != nil {
			continue
		}
		if n.JobID != jobID {
			continue
		}
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SentAt.Before(out[j].SentAt) })
	return out, nil
}

// NoticeCount returns how many notices exist for a job.
func (s *Service) NoticeCount(jobID string) (int, error) {
	notices, err := s.ListNotices(jobID)
	if err != nil {
		return 0, err
	}
	return len(notices), nil
}
