package climate

import "time"

// Reading is one sampled environment observation.
type Reading struct {
	ID           string    `json:"id"`
	GreenhouseID string    `json:"greenhouse_id"`
	Seq          int       `json:"seq"`
	TempC        float64   `json:"temp_c"`
	Humidity     float64   `json:"humidity"`
	LightLux     float64   `json:"light_lux"`
	SoilMoisture float64   `json:"soil_moisture"`
	CollectedAt  time.Time `json:"collected_at"`
}

// DeviceRecord is a durable trace of a greenhouse state or command event.
type DeviceRecord struct {
	ID           string    `json:"id"`
	GreenhouseID string    `json:"greenhouse_id"`
	Kind         string    `json:"kind"`
	Detail       string    `json:"detail"`
	RecordedAt   time.Time `json:"recorded_at"`
}

// Cursor tracks the durable sampling position of a greenhouse.
type Cursor struct {
	GreenhouseID string    `json:"greenhouse_id"`
	Position     int       `json:"position"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// UploadCursor tracks how many reading segments were durably acknowledged.
type UploadCursor struct {
	GreenhouseID string    `json:"greenhouse_id"`
	Position     int       `json:"position"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Ack is the durable acknowledgment of an uploaded reading segment.
type Ack struct {
	ID           string    `json:"id"`
	GreenhouseID string    `json:"greenhouse_id"`
	Segment      string    `json:"segment"`
	Seq          int       `json:"seq"`
	ReceivedAt   time.Time `json:"received_at"`
}

// Rule is one published environment control threshold version.
type Rule struct {
	ID              string    `json:"id"`
	GreenhouseID    string    `json:"greenhouse_id"`
	Version         int       `json:"version"`
	SoilMoistureMin float64   `json:"soil_moisture_min"`
	TempMax         float64   `json:"temp_max"`
	PublishedAt     time.Time `json:"published_at"`
}

// WindowState is the lifecycle position of an environment statistics window.
type WindowState string

const (
	WindowOpen   WindowState = "open"
	WindowClosed WindowState = "closed"
)

// Window is an environment statistics aggregation window.
type Window struct {
	ID           string      `json:"id"`
	GreenhouseID string      `json:"greenhouse_id"`
	Period       string      `json:"period"`
	Start        time.Time   `json:"start"`
	End          time.Time   `json:"end"`
	State        WindowState `json:"state"`
	ClosedAt     time.Time   `json:"closed_at"`
}

// Summary is the durable aggregation of one environment window.
type Summary struct {
	WindowID     string    `json:"window_id"`
	GreenhouseID string    `json:"greenhouse_id"`
	Period       string    `json:"period"`
	AvgTemp      float64   `json:"avg_temp"`
	AvgHumidity  float64   `json:"avg_humidity"`
	AvgMoisture  float64   `json:"avg_moisture"`
	MinTemp      float64   `json:"min_temp"`
	MaxTemp      float64   `json:"max_temp"`
	ReadingCount int       `json:"reading_count"`
	SummarizedAt time.Time `json:"summarized_at"`
}
