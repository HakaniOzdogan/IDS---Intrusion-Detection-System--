package hids

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"sync"
)

// FIM change types, reported in a fim_change Event's metadata.
const (
	FIMCreated            = "created"
	FIMDeleted            = "deleted"
	FIMContentModified    = "content_modified"
	FIMPermissionModified = "permission_modified"
	FIMOwnershipModified  = "ownership_modified"
)

// FileState is a snapshot of a watched file used to detect drift.
type FileState struct {
	Exists bool
	Hash   string // hex SHA-256; empty if the file didn't exist
	Mode   os.FileMode
	Owner  string
	Size   int64
}

func snapshot(path string) (FileState, error) {
	fi, err := os.Stat(path)
	if os.IsNotExist(err) {
		return FileState{Exists: false}, nil
	}
	if err != nil {
		return FileState{}, err
	}

	hash, err := hashFile(path)
	if err != nil {
		return FileState{}, err
	}

	return FileState{
		Exists: true,
		Hash:   hash,
		Mode:   fi.Mode(),
		Owner:  fileOwner(fi),
		Size:   fi.Size(),
	}, nil
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Baseline holds the last-known-good state of a set of watched paths and
// detects drift from it. Establishing the baseline correctly at startup
// matters: if it's built from an already-compromised or mid-change state,
// every subsequent legitimate change looks the same as every illegitimate
// one — see md/05-HIDS-MODULE.md's note on false-positive storms from a bad
// baseline.
type Baseline struct {
	mu    sync.Mutex
	state map[string]FileState
}

// NewBaseline snapshots every path now, establishing the initial baseline.
// A path that doesn't exist yet is a valid baseline state (Exists: false) —
// its later creation is itself a reportable change.
func NewBaseline(paths []string) (*Baseline, error) {
	b := &Baseline{state: make(map[string]FileState, len(paths))}
	for _, p := range paths {
		st, err := snapshot(p)
		if err != nil {
			return nil, fmt.Errorf("hids: baselining %q: %w", p, err)
		}
		b.state[p] = st
	}
	return b, nil
}

// Check re-snapshots path and compares it against the stored baseline. If
// something changed, it returns the change type and updates the baseline to
// the new state (so the next Check reports the *next* drift, not the same
// one again). ok is false when nothing changed.
func (b *Baseline) Check(path string) (changeType string, old, current FileState, ok bool, err error) {
	current, err = snapshot(path)
	if err != nil {
		return "", FileState{}, FileState{}, false, err
	}

	b.mu.Lock()
	old = b.state[path]
	b.mu.Unlock()

	changeType, changed := classify(old, current)
	if !changed {
		return "", old, current, false, nil
	}

	b.mu.Lock()
	b.state[path] = current
	b.mu.Unlock()

	return changeType, old, current, true, nil
}

func classify(old, cur FileState) (string, bool) {
	switch {
	case !old.Exists && cur.Exists:
		return FIMCreated, true
	case old.Exists && !cur.Exists:
		return FIMDeleted, true
	case !old.Exists && !cur.Exists:
		return "", false
	case old.Hash != cur.Hash:
		return FIMContentModified, true
	case old.Mode != cur.Mode:
		return FIMPermissionModified, true
	case old.Owner != cur.Owner:
		return FIMOwnershipModified, true
	default:
		return "", false
	}
}
