package hids

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

func TestSensorEmitsSSHLoginFailEvent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "auth.log")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatalf("create log file: %v", err)
	}

	bus := core.NewEventBus(8)
	sub, _ := bus.Subscribe()

	s := NewSensor(bus, nil)
	defer s.Close()
	if err := s.WatchLogFile(path); err != nil {
		t.Fatalf("WatchLogFile: %v", err)
	}

	appendLine(t, path, "<38>Jan 15 10:23:45 myhost sshd[1]: Failed password for root from 203.0.113.5 port 22 ssh2")

	select {
	case ev := <-sub:
		if ev.Type != "ssh_login_fail" {
			t.Fatalf("Type = %q, want ssh_login_fail", ev.Type)
		}
		if ev.SourceIP != "203.0.113.5" {
			t.Fatalf("SourceIP = %q, want 203.0.113.5", ev.SourceIP)
		}
		if ev.Source != core.SourceHIDS {
			t.Fatalf("Source = %q, want hids", ev.Source)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for ssh_login_fail event")
	}
}

func TestSensorEmitsFIMChangeEvent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "critical.conf")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	bus := core.NewEventBus(8)
	sub, _ := bus.Subscribe()

	s := NewSensor(bus, nil)
	defer s.Close()
	if err := s.WatchFileIntegrity([]string{path}); err != nil {
		t.Fatalf("WatchFileIntegrity: %v", err)
	}

	if err := os.WriteFile(path, []byte("tampered"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	select {
	case ev := <-sub:
		if ev.Type != "fim_change" {
			t.Fatalf("Type = %q, want fim_change", ev.Type)
		}
		if ev.Metadata["change_type"] != FIMContentModified {
			t.Fatalf("change_type = %v, want %q", ev.Metadata["change_type"], FIMContentModified)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for fim_change event")
	}
}
