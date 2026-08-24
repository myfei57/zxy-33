package fertigation

import "time"

// Job is one planned fertigation operation.
type Job struct {
	ID           string    `json:"id"`
	GreenhouseID string    `json:"greenhouse_id"`
	Crop         string    `json:"crop"`
	VolumeL      float64   `json:"volume_l"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

// Notice is one delivery of an operation notice.
type Notice struct {
	ID           string    `json:"id"`
	JobID        string    `json:"job_id"`
	GreenhouseID string    `json:"greenhouse_id"`
	Channel      string    `json:"channel"`
	Status       string    `json:"status"`
	SentAt       time.Time `json:"sent_at"`
}

// ConfirmRecord is the durable confirmation of one notice.
type ConfirmRecord struct {
	ID          string    `json:"id"`
	NoticeID    string    `json:"notice_id"`
	JobID       string    `json:"job_id"`
	ConfirmedAt time.Time `json:"confirmed_at"`
}
