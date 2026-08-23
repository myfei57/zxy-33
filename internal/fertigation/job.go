package fertigation

import (
	"fmt"
	"sort"

	"github.com/google/uuid"

	"farmctl/internal/store"
)

// CreateJob plans a new fertigation operation.
func (s *Service) CreateJob(greenhouseID, crop string, volumeL float64) (Job, error) {
	if greenhouseID == "" || crop == "" || volumeL <= 0 {
		return Job{}, fmt.Errorf("greenhouse, crop and positive volume are required")
	}
	job := Job{
		ID:           uuid.NewString(),
		GreenhouseID: greenhouseID,
		Crop:         crop,
		VolumeL:      volumeL,
		Status:       "planned",
		CreatedAt:    s.clock.Now(),
	}
	if err := store.WriteJSONAtomic(s.JobPath(job.ID), job); err != nil {
		return Job{}, err
	}
	return job, nil
}

// SaveJob persists a job record.
func (s *Service) SaveJob(j Job) error {
	return store.WriteJSONAtomic(s.JobPath(j.ID), j)
}

// LoadJob reads a job record.
func (s *Service) LoadJob(id string) (Job, error) {
	var j Job
	if err := store.ReadJSON(s.JobPath(id), &j); err != nil {
		return Job{}, err
	}
	return j, nil
}

// ListJobs returns the jobs of a greenhouse.
func (s *Service) ListJobs(greenhouseID string) ([]Job, error) {
	names, err := store.ListFiles(s.store.Join("fertigation", "jobs"), ".json")
	if err != nil {
		return nil, err
	}
	out := make([]Job, 0, len(names))
	for _, id := range names {
		j, err := s.LoadJob(id)
		if err != nil {
			continue
		}
		if greenhouseID != "" && j.GreenhouseID != greenhouseID {
			continue
		}
		out = append(out, j)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}
