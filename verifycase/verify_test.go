package verifycase

import (
	"testing"

	"farmctl/internal/audit"
	"farmctl/internal/climate"
	"farmctl/internal/clock"
	"farmctl/internal/quota"
	"farmctl/internal/store"
)

func TestGreenhouseQuotaRejectsBeforeWrite(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := clock.SystemClock{}
	q := quota.New(root, clk)
	a := audit.New(root, clk)
	if err := q.Configure("gh-1", 0); err != nil {
		t.Fatal(err)
	}
	if err := q.Add("gh-1", 1); err != nil {
		t.Fatal(err)
	}
	cl := climate.New(root, clk, q, a)
	_, err := cl.Sample("gh-1", 22, 60, 28000, 30)
	if err == nil {
		t.Fatal("expected the over-quota sample to be rejected")
	}
	if store.Exists(root.Join("climate", "readings", "gh-1", "000001.json")) {
		t.Fatalf("over-quota reading persisted to disk")
	}
}
