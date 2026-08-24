package verifycase

import (
	"testing"

	"farmctl/internal/audit"
	"farmctl/internal/climate"
	"farmctl/internal/clock"
	"farmctl/internal/device"
	"farmctl/internal/irrigation"
	"farmctl/internal/quota"
	"farmctl/internal/store"
)

func TestIrrigationRuleCurrentVersion(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := clock.SystemClock{}
	q := quota.New(root, clk)
	a := audit.New(root, clk)
	cl := climate.New(root, clk, q, a)
	dv := device.New(root, clk)
	if err := dv.RegisterActuator(device.Actuator{
		ID:           "valve-1",
		GreenhouseID: "gh-1",
		Kind:         "valve",
		Label:        "主灌溉阀",
		State:        "closed",
	}); err != nil {
		t.Fatal(err)
	}
	irr := irrigation.New(root, clk, cl, dv)
	if _, err := cl.PublishRule(climate.Rule{
		ID:              "r1",
		GreenhouseID:    "gh-1",
		Version:         1,
		SoilMoistureMin: 30,
		TempMax:         32,
	}); err != nil {
		t.Fatal(err)
	}
	v1, err := irr.Check(climate.Reading{GreenhouseID: "gh-1", Seq: 1, SoilMoisture: 25, TempC: 23})
	if err != nil {
		t.Fatal(err)
	}
	if v1.Action != irrigation.ActionIrrigate {
		t.Fatalf("want irrigate under the first rule, got %s", v1.Action)
	}
	if _, err := cl.PublishRule(climate.Rule{
		ID:              "r2",
		GreenhouseID:    "gh-1",
		Version:         2,
		SoilMoistureMin: 20,
		TempMax:         32,
	}); err != nil {
		t.Fatal(err)
	}
	v2, err := irr.Check(climate.Reading{GreenhouseID: "gh-1", Seq: 2, SoilMoisture: 25, TempC: 23})
	if err != nil {
		t.Fatal(err)
	}
	if v2.Action != irrigation.ActionNone {
		t.Fatalf("stale rule still triggers irrigation: %s", v2.Action)
	}
}
