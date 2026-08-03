package hids

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

type lineCollector struct {
	mu    sync.Mutex
	lines []string
}

func (c *lineCollector) handle(_, line string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lines = append(c.lines, line)
}

func (c *lineCollector) snapshot() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.lines))
	copy(out, c.lines)
	return out
}

func waitForLines(t *testing.T, c *lineCollector, want int) []string {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if got := c.snapshot(); len(got) >= want {
			return got
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %d lines, got %v", want, c.snapshot())
	return nil
}

func TestTailerCapturesAppendedLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.log")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatalf("create log file: %v", err)
	}

	c := &lineCollector{}
	tailer, err := NewTailer(path, c.handle, nil)
	if err != nil {
		t.Fatalf("NewTailer: %v", err)
	}
	defer tailer.Close()

	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open for append: %v", err)
	}
	if _, err := f.WriteString("line1\nline2\n"); err != nil {
		t.Fatalf("write: %v", err)
	}
	f.Close()

	got := waitForLines(t, c, 2)
	if got[0] != "line1" || got[1] != "line2" {
		t.Fatalf("unexpected lines: %v", got)
	}
}

// TestTailerSurvivesRotation simulates classic logrotate behavior: the
// current file is renamed away and a fresh, empty file takes its place.
// A tailer that keeps watching the old file handle (instead of the path)
// would silently stop seeing new data — this is the scenario
// md/05-HIDS-MODULE.md calls out as a classic trap.
func TestTailerSurvivesRotation(t *testing.T) {
	if runtime.GOOS == "windows" {
		// Go's os.Open on Windows doesn't request FILE_SHARE_DELETE, so an
		// external rotator can't rename a file this process still has open
		// — a Windows OS restriction, not something this package's logic
		// controls. Real logrotate-style rename rotation is exercised in CI
		// (Linux); TestTailerSurvivesCopytruncate below covers the rotation
		// style that actually works against an open file on Windows.
		t.Skip("rename-while-open rotation isn't representable on Windows; see comment")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "test.log")
	if err := os.WriteFile(path, []byte("before-rotate\n"), 0o644); err != nil {
		t.Fatalf("create log file: %v", err)
	}

	c := &lineCollector{}
	tailer, err := NewTailer(path, c.handle, nil)
	if err != nil {
		t.Fatalf("NewTailer: %v", err)
	}
	defer tailer.Close()

	// Write before rotation.
	appendLine(t, path, "line-before-rotation")
	waitForLines(t, c, 1)

	// Rotate: move the file aside, then recreate it fresh under the same name.
	if err := os.Rename(path, path+".1"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatalf("recreate log file: %v", err)
	}
	time.Sleep(100 * time.Millisecond) // let the watcher observe remove+create

	appendLine(t, path, "line-after-rotation")

	got := waitForLines(t, c, 2)
	if got[0] != "line-before-rotation" || got[1] != "line-after-rotation" {
		t.Fatalf("lost data across rotation: %v", got)
	}
}

func TestTailerSurvivesCopytruncate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.log")
	if err := os.WriteFile(path, []byte("first\n"), 0o644); err != nil {
		t.Fatalf("create log file: %v", err)
	}

	c := &lineCollector{}
	tailer, err := NewTailer(path, c.handle, nil)
	if err != nil {
		t.Fatalf("NewTailer: %v", err)
	}
	defer tailer.Close()

	appendLine(t, path, "before-truncate")
	waitForLines(t, c, 1)

	// copytruncate: truncate in place, same inode/handle, no rename.
	if err := os.Truncate(path, 0); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	time.Sleep(50 * time.Millisecond)
	appendLine(t, path, "after-truncate")

	got := waitForLines(t, c, 2)
	if got[1] != "after-truncate" {
		t.Fatalf("unexpected lines after copytruncate: %v", got)
	}
}

func appendLine(t *testing.T, path, line string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open for append: %v", err)
	}
	defer f.Close()
	if _, err := f.WriteString(line + "\n"); err != nil {
		t.Fatalf("write: %v", err)
	}
}
