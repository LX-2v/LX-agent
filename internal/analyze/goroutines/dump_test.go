package goroutines

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/pprof/profile"
)

func TestParseGroupsByStateAndStack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "goroutines.txt")
	dump := "goroutine 1 [chan receive]:\nmain.wait()\n\ngoroutine 2 [chan receive]:\nmain.wait()\n\ngoroutine 3 [running]:\nmain.work()\n"
	if err := os.WriteFile(path, []byte(dump), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := Parse(context.Background(), path, 4096, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 3 || len(got.Groups) != 1 || got.Groups[0].Count != 2 || !got.Truncated {
		t.Fatalf("unexpected result: %#v", got)
	}
}

func TestParseRejectsOversizedDump(t *testing.T) {
	path := filepath.Join(t.TempDir(), "large.txt")
	if err := os.WriteFile(path, []byte("goroutine 1 [running]:\nmain.work()\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(context.Background(), path, 4, 10); err == nil {
		t.Fatal("expected size error")
	}
}

func TestParseHonorsCanceledContext(t *testing.T) {
	path := filepath.Join(t.TempDir(), "goroutines.txt")
	if err := os.WriteFile(path, []byte("goroutine 1 [running]:\nmain.work()\n"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Parse(ctx, path, 4096, 10); err != context.Canceled {
		t.Fatalf("Parse error = %v, want context.Canceled", err)
	}
}

func TestParseRejectsInvalidLimits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "goroutines.txt")
	if err := os.WriteFile(path, []byte("goroutine 1 [running]:\nmain.work()\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, limit := range []int64{0, -1} {
		if _, err := Parse(context.Background(), path, limit, 10); err == nil {
			t.Errorf("Parse byte limit %d expected error", limit)
		}
	}
	for _, n := range []int{0, 101} {
		if _, err := Parse(context.Background(), path, 4096, n); err == nil {
			t.Errorf("Parse n %d expected error", n)
		}
	}
}

func TestParseTruncatesLongStateLinesAndStacks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "goroutines.txt")
	state := string(make([]byte, 257))
	stack := strings.Repeat("x", 257)
	dump := "goroutine 1 [" + state + "]:" + "\n" + strings.Repeat("frame()\n", 9) + stack + "\n"
	if err := os.WriteFile(path, []byte(dump), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := Parse(context.Background(), path, 4096, 10)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Truncated || len(got.Groups) != 1 || len(got.Groups[0].Stack) != 8 || len(got.Groups[0].State) != 256 {
		t.Fatalf("expected bounded, truncated result: %#v", got)
	}
}

func TestFromProfileHonorsCancellationAndLimits(t *testing.T) {
	p := &profile.Profile{Sample: []*profile.Sample{{Value: []int64{1}}}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := FromProfile(ctx, p, 10); err != context.Canceled {
		t.Fatalf("FromProfile error = %v, want context.Canceled", err)
	}
	for _, n := range []int{0, 101} {
		if _, err := FromProfile(context.Background(), p, n); err == nil {
			t.Errorf("FromProfile n %d expected error", n)
		}
	}
}

func TestCommittedGoroutineFixtureAccuracy(t *testing.T) {
	path := filepath.Join("..", "..", "..", "testdata", "goroutines.txt")
	got, err := Parse(context.Background(), path, 64<<20, 3)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, group := range got.Groups {
		if group.Count >= 12 {
			found = true
		}
	}
	if got.Total < 12 || !found {
		t.Fatalf("leaked goroutine group absent from top 3: %#v", got)
	}
}
