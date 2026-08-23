package verifycase

import (
	"os"
	"path/filepath"
	"testing"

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

func TestClimateCursorAfterReadingDurable(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := clock.SystemClock{}
	q := quota.New(root, clk)
	a := audit.New(root, clk)
	if err := q.Configure("gh-1", 100); err != nil {
		t.Fatal(err)
	}
	cl := climate.New(root, clk, q, a)
	blockDir(t, root.Join("climate", "readings", "gh-1"))
	_, err := cl.Sample("gh-1", 22.5, 62, 28000, 30)
	if err == nil {
		t.Fatal("expected the reading write to fail")
	}
	cur, err := cl.CursorPosition("gh-1")
	if err != nil {
		t.Fatal(err)
	}
	if cur.Position != 0 {
		t.Fatalf("cursor advanced without a durable reading: %d", cur.Position)
	}
}
