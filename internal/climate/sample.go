package climate

import (
	"fmt"

	"github.com/google/uuid"
)

// Sample captures one environment observation. The reading must be durable
// before the sampling cursor advances and the audit success event lands.
func (s *Service) Sample(greenhouseID string, tempC, humidity, lightLux, soilMoisture float64) (Reading, error) {
	seq, err := s.Next(greenhouseID)
	if err != nil {
		return Reading{}, err
	}
	r := Reading{
		ID:           uuid.NewString(),
		GreenhouseID: greenhouseID,
		Seq:          seq,
		TempC:        tempC,
		Humidity:     humidity,
		LightLux:     lightLux,
		SoilMoisture: soilMoisture,
		CollectedAt:  s.clock.Now(),
	}
	if err := s.Append(r); err != nil {
		return Reading{}, err
	}
	return r, nil
}

// ReadingPath returns the persisted location of one reading.
func (s *Service) ReadingPath(greenhouseID string, seq int) string {
	return s.store.Join("climate", "readings", greenhouseID, fmt.Sprintf("%06d.json", seq))
}
