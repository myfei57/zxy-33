package console

import (
	"time"

	"farmctl/internal/device"
	"farmctl/internal/ns"
)

// SeedDemo loads a demo park, greenhouses, sensors, rules and batches when the
// store is empty so the console is immediately explorable.
func (s *Server) SeedDemo() error {
	park := ns.Park{ID: "park-01", Name: "上海崇明智慧农业园", Location: "崇明区"}
	if err := s.ns.RegisterPark(park); err != nil {
		return err
	}
	zone := ns.Zone{ID: "zone-01", ParkID: park.ID, Name: "一期叶菜区"}
	if err := s.ns.RegisterZone(zone); err != nil {
		return err
	}
	zone2 := ns.Zone{ID: "zone-02", ParkID: park.ID, Name: "二期茄果区"}
	if err := s.ns.RegisterZone(zone2); err != nil {
		return err
	}
	houses := []struct {
		name, model, zoneID string
		sqm, sensors        int
	}{
		{"一号棚", "F-100", zone.ID, 1200, 8},
		{"二号棚", "F-100", zone.ID, 1200, 8},
		{"三号棚", "F-200", zone2.ID, 1500, 10},
	}
	for _, h := range houses {
		gh, err := s.greenhouses.Register(h.name, h.model, park.ID, h.zoneID, h.sqm, h.sensors)
		if err != nil {
			return err
		}
		if err := s.ns.AssignGreenhouse(gh.ZoneID, gh.ID); err != nil {
			return err
		}
		if err := s.quota.Configure(gh.ID, h.sensors); err != nil {
			return err
		}
		devices := []struct{ kind, label string }{
			{"shutter", "东侧卷帘"},
			{"valve", "主灌溉阀"},
			{"fan", "顶部风机"},
			{"fan", "侧窗风机"},
		}
		for _, d := range devices {
			attached, err := s.greenhouses.AttachDevice(gh.ID, d.kind, d.label)
			if err != nil {
				return err
			}
			if err := s.devices.RegisterActuator(device.Actuator{
				ID:           attached.ID,
				GreenhouseID: gh.ID,
				Kind:         d.kind,
				Label:        d.label,
				State:        "closed",
			}); err != nil {
				return err
			}
		}
		if _, err := s.irrigation.PublishRule(gh.ID, 30, 32); err != nil {
			return err
		}
		now := time.Now()
		if _, err := s.climate.OpenWindow(gh.ID, "2026-W34", now.Add(-7*24*time.Hour), now); err != nil {
			return err
		}
		for i := 0; i < 5; i++ {
			if _, err := s.climate.Sample(gh.ID, 22.5+float64(i)*0.3, 62, 28000, 26+float64(i)); err != nil {
				return err
			}
		}
		if err := s.climate.Upload(gh.ID, "seg-1", []int{1, 2, 3, 4, 5}); err != nil {
			return err
		}
		if _, err := s.fertigation.CreateJob(gh.ID, "生菜", 120); err != nil {
			return err
		}
		b, err := s.harvest.Create(gh.ID, "生菜", "奶油生菜", 86.5, now.Add(-2*time.Hour))
		if err != nil {
			return err
		}
		if _, err := s.harvest.Store(b); err != nil {
			return err
		}
		if err := s.harvest.AddStock(gh.ID, b.Crop, b.WeightKG); err != nil {
			return err
		}
	}
	return nil
}
