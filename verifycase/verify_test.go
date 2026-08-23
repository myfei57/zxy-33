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

func TestClimateCursorAfterAckDurable(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := clock.SystemClock{}
	q := quota.New(root, clk)
	a := audit.New(root, clk)
	cl := climate.New(root, clk, q, a)
	blockDir(t, root.Join("climate", "acks", "gh-1"))
	if err := cl.Upload("gh-1", "seg-1", []int{1, 2, 3}); err == nil {
		t.Fatal("expected the ack write to fail")
	}
	cur, err := cl.UploadCursorPosition("gh-1")
	if err != nil {
		t.Fatal(err)
	}
	if cur.Position != 0 {
		t.Fatalf("upload cursor advanced without a durable ack: %d", cur.Position)
	}
}
