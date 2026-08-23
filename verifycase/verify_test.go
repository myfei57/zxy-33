package verifycase

import (
	"os"
	"path/filepath"
	"testing"

	"farmctl/internal/audit"
	"farmctl/internal/climate"
	"farmctl/internal/clock"
	"farmctl/internal/greenhouse"
	"farmctl/internal/quota"
	"farmctl/internal/store"
)

func blockDir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("blocked"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestGreenhouseStateAfterRecordDurable(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := clock.SystemClock{}
	q := quota.New(root, clk)
	a := audit.New(root, clk)
	cl := climate.New(root, clk, q, a)
	gs, err := greenhouse.New(root, clk)
	if err != nil {
		t.Fatal(err)
	}
	g, err := gs.Register("一号棚", "F-100", "park-1", "zone-1", 1200, 8)
	if err != nil {
		t.Fatal(err)
	}
	if err := gs.SetState(g.ID, greenhouse.StateManual, nil); err != nil {
		t.Fatal(err)
	}
	blockDir(t, root.Join("climate", "records", g.ID))
	err = gs.SetState(g.ID, greenhouse.StateMaintenance, func() error {
		return cl.RecordDevice(climate.DeviceRecord{
			ID:           "rec-1",
			GreenhouseID: g.ID,
			Kind:         "state",
			Detail:       "maintenance",
			RecordedAt:   clk.Now(),
		})
	})
	if err == nil {
		t.Fatal("expected the device record write to fail")
	}
	cur, err := gs.Current(g.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cur.State == greenhouse.StateMaintenance {
		t.Fatalf("greenhouse marked maintenance without a durable record: %s", cur.State)
	}
}
