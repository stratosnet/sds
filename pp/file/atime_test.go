package file

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAccessTime(t *testing.T) {
	// Create a temporary file
	dir := t.TempDir()
	fp := filepath.Join(dir, "testfile.txt")
	if err := os.WriteFile(fp, []byte("test"), 0644); err != nil {
		t.Fatal("failed to create test file:", err)
	}

	before := time.Now()

	// Read it to update access time
	if _, err := os.ReadFile(fp); err != nil {
		t.Fatal("failed to read test file:", err)
	}

	stat, err := os.Stat(fp)
	if err != nil {
		t.Fatal("failed to stat test file:", err)
	}

	ts := accessTime(stat)

	// Access time should be a valid timestamp (after Unix epoch, not zero)
	if ts.Sec == 0 && ts.Nsec == 0 {
		t.Fatal("accessTime returned zero timestamp")
	}

	// Access time should be reasonably recent (within 1 minute of 'before')
	at := time.Unix(ts.Sec, ts.Nsec)
	diff := before.Sub(at)
	if diff < 0 {
		diff = -diff
	}
	if diff > time.Minute {
		t.Errorf("accessTime too far from wall clock: got %v, want within 1 minute of %v (diff: %v)", at, before, diff)
	}
}
