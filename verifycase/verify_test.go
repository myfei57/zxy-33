package verifycase

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"farmctl/internal/audit"
	"farmctl/internal/climate"
	"farmctl/internal/clock"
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

func TestClimateWindowAfterSummaryDurable(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := clock.SystemClock{}
	q := quota.New(root, clk)
	a := audit.New(root, clk)
	cl := climate.New(root, clk, q, a)
	now := clk.Now()
	win, err := cl.OpenWindow("gh-1", "2026-W34", now.Add(-7*24*time.Hour), now)
	if err != nil {
		t.Fatal(err)
	}
	blockDir(t, root.Join("climate", "summaries"))
	if err := cl.CloseWindow(win.ID); err == nil {
		t.Fatal("expected the summary write to fail")
	}
	w, err := cl.LoadWindow(win.ID)
	if err != nil {
		t.Fatal(err)
	}
	if w.State == climate.WindowClosed {
		t.Fatalf("statistics window closed without a durable summary")
	}
}
