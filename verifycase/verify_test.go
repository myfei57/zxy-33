package verifycase

import (
	"testing"

	"farmctl/internal/clock"
	"farmctl/internal/fertigation"
	"farmctl/internal/store"
)

func TestFertigationRetrySkipsConfirmed(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := clock.SystemClock{}
	fs := fertigation.New(root, clk)
	job, err := fs.CreateJob("gh-1", "生菜", 120)
	if err != nil {
		t.Fatal(err)
	}
	n, err := fs.SendNotice(job.ID, "sms")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.ConfirmNotice(n.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := fs.RetryPending(job.ID); err != nil {
		t.Fatal(err)
	}
	count, err := fs.NoticeCount(job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("confirmed notice delivered %d times", count)
	}
}
