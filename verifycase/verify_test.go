package verifycase

import (
	"testing"

	"farmctl/internal/audit"
	"farmctl/internal/climate"
	"farmctl/internal/clock"
	"farmctl/internal/console"
	"farmctl/internal/device"
	"farmctl/internal/fertigation"
	"farmctl/internal/greenhouse"
	"farmctl/internal/harvest"
	"farmctl/internal/irrigation"
	"farmctl/internal/ns"
	"farmctl/internal/quota"
	"farmctl/internal/report"
	"farmctl/internal/store"
)

func TestGreenhouseQueryCurrentState(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := clock.SystemClock{}
	q := quota.New(root, clk)
	a := audit.New(root, clk)
	cl := climate.New(root, clk, q, a)
	gs, err := greenhouse.New(root, clk)
	if err != nil {
		t.Fatal(err)
	}
	dv := device.New(root, clk)
	irr := irrigation.New(root, clk, cl, dv)
	fert := fertigation.New(root, clk)
	hs := harvest.New(root, clk)
	namespaces := ns.New(root, clk)
	rep := report.New(root, clk, cl)
	server := console.New(root, clk, namespaces, gs, cl, irr, fert, hs, q, a, dv, rep)
	g, err := gs.Register("一号棚", "F-100", "park-1", "zone-1", 1200, 8)
	if err != nil {
		t.Fatal(err)
	}
	if err := server.ChangeState(g.ID, string(greenhouse.StateManual)); err != nil {
		t.Fatal(err)
	}
	views, err := server.ListGreenhouses("")
	if err != nil {
		t.Fatal(err)
	}
	if len(views) != 1 {
		t.Fatalf("want 1 greenhouse, got %d", len(views))
	}
	if views[0].State != string(greenhouse.StateManual) {
		t.Fatalf("console served stale greenhouse state: %s", views[0].State)
	}
}
