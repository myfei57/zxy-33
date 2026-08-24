package verifycase

import (
	"os"
	"path/filepath"
	"testing"

	"farmctl/internal/clock"
	"farmctl/internal/harvest"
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

func TestHarvestAfterFileDurable(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := clock.SystemClock{}
	hs := harvest.New(root, clk)
	b, err := hs.Create("gh-1", "生菜", "奶油生菜", 86.5, clk.Now())
	if err != nil {
		t.Fatal(err)
	}
	blockDir(t, root.Join("harvest", "files"))
	if _, err := hs.Store(b); err == nil {
		t.Fatal("expected the batch file write to fail")
	}
	stored, err := hs.LoadBatch(b.ID)
	if err == nil && stored.Stored {
		t.Fatalf("batch marked stored without a durable file")
	}
}
