package hids

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBaselineDetectsContentChange(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "watched.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	b, err := NewBaseline([]string{path})
	if err != nil {
		t.Fatalf("NewBaseline: %v", err)
	}

	// No change yet: baselining itself must not report a drift.
	if _, _, _, changed, err := b.Check(path); err != nil || changed {
		t.Fatalf("expected no change right after baselining, got changed=%v err=%v", changed, err)
	}

	if err := os.WriteFile(path, []byte("modified"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	changeType, _, _, changed, err := b.Check(path)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !changed || changeType != FIMContentModified {
		t.Fatalf("changeType=%q changed=%v, want %q/true", changeType, changed, FIMContentModified)
	}

	// The baseline should now reflect the new content, so checking again
	// with no further changes must not re-report the same drift.
	if _, _, _, changedAgain, err := b.Check(path); err != nil || changedAgain {
		t.Fatalf("expected no repeat change, got changed=%v err=%v", changedAgain, err)
	}
}

func TestBaselineDetectsCreationAndDeletion(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "not-yet-created.txt")

	b, err := NewBaseline([]string{path})
	if err != nil {
		t.Fatalf("NewBaseline: %v", err)
	}

	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	changeType, _, _, changed, err := b.Check(path)
	if err != nil || !changed || changeType != FIMCreated {
		t.Fatalf("changeType=%q changed=%v err=%v, want %q/true", changeType, changed, err, FIMCreated)
	}

	if err := os.Remove(path); err != nil {
		t.Fatalf("remove: %v", err)
	}
	changeType, _, _, changed, err = b.Check(path)
	if err != nil || !changed || changeType != FIMDeleted {
		t.Fatalf("changeType=%q changed=%v err=%v, want %q/true", changeType, changed, err, FIMDeleted)
	}
}

func TestBaselineDetectsPermissionChange(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "perms.txt")
	if err := os.WriteFile(path, []byte("data"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	b, err := NewBaseline([]string{path})
	if err != nil {
		t.Fatalf("NewBaseline: %v", err)
	}

	// 0o444 (read-only) rather than something like 0o600: Windows only maps
	// the read-only attribute onto os.FileMode, so a chmod that doesn't
	// touch that bit (e.g. 644 -> 600) is invisible to os.Stat there. 444
	// is the one permission change that's detectable on every platform this
	// project targets.
	if err := os.Chmod(path, 0o444); err != nil {
		t.Fatalf("chmod: %v", err)
	}

	changeType, _, _, changed, err := b.Check(path)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !changed || changeType != FIMPermissionModified {
		t.Fatalf("changeType=%q changed=%v, want %q/true", changeType, changed, FIMPermissionModified)
	}

	// Restore write permission so t.TempDir() cleanup can remove the file.
	t.Cleanup(func() { os.Chmod(path, 0o644) })
}

func TestFIMWatcherPublishesOnContentChange(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "watched.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	changes := make(chan string, 4)
	w, err := NewFIMWatcher([]string{path}, func(p, changeType string, _, _ FileState) {
		changes <- changeType
	}, nil)
	if err != nil {
		t.Fatalf("NewFIMWatcher: %v", err)
	}
	defer w.Close()

	if err := os.WriteFile(path, []byte("modified"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	select {
	case ct := <-changes:
		if ct != FIMContentModified {
			t.Fatalf("changeType = %q, want %q", ct, FIMContentModified)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for FIM change notification")
	}
}
