package storage

import (
	"path/filepath"
	"testing"
)

func TestCheckDiskSpaceReportsUsage(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "ids.db")

	usage, warn, err := CheckDiskSpace(dbPath, 90)
	if err != nil {
		t.Fatalf("CheckDiskSpace: %v", err)
	}
	if usage.TotalBytes == 0 {
		t.Error("expected a non-zero total disk size for a real filesystem")
	}
	if usage.FreeBytes > usage.TotalBytes {
		t.Errorf("free (%d) > total (%d), impossible", usage.FreeBytes, usage.TotalBytes)
	}
	// A freshly created temp dir on a dev/CI machine should have plenty of
	// room — this isn't testing the threshold logic (that's
	// TestDiskUsageUsedPercent below), just that CheckDiskSpace's own
	// wiring doesn't misfire on an obviously-not-full disk.
	if warn {
		t.Logf("warn=true — unusual but not necessarily wrong if this disk really is >90%% full: %+v", usage)
	}
}

func TestDiskUsageUsedPercent(t *testing.T) {
	cases := []struct {
		usage DiskUsage
		want  float64
	}{
		{DiskUsage{TotalBytes: 100, FreeBytes: 25}, 75},
		{DiskUsage{TotalBytes: 100, FreeBytes: 100}, 0},
		{DiskUsage{TotalBytes: 100, FreeBytes: 0}, 100},
		{DiskUsage{TotalBytes: 0, FreeBytes: 0}, 0}, // no divide-by-zero
	}
	for _, c := range cases {
		if got := c.usage.UsedPercent(); got != c.want {
			t.Errorf("UsedPercent(%+v) = %v, want %v", c.usage, got, c.want)
		}
	}
}

func TestCheckDiskSpaceWarnsAtThreshold(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "ids.db")

	// A threshold of 0 must always trip the warning (any real disk is at
	// least 0% used) — exercises the warn=true path without needing to
	// actually fill a disk.
	_, warn, err := CheckDiskSpace(dbPath, 0)
	if err != nil {
		t.Fatalf("CheckDiskSpace: %v", err)
	}
	if !warn {
		t.Error("expected warn=true with a 0%% threshold")
	}
}
