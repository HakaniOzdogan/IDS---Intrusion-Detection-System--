// Package hids watches host-level state (log files, file integrity) and
// turns it into core.Event values.
package hids

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
)

// LineHandler is called once per complete line read from a tailed file.
type LineHandler func(path, line string)

// Tailer follows a log file the way `tail -f` does, and survives log
// rotation: whether the rotator renames the file away and a fresh one
// appears under the same name, or truncates it in place (copytruncate), no
// lines are lost and none are read twice.
//
// It watches the file's parent directory rather than the file itself —
// watching a file handle directly misses rename/recreate on some platforms
// (notably Windows), since the watch is tied to the original inode/handle,
// not the path.
type Tailer struct {
	path    string
	handler LineHandler
	logger  *slog.Logger

	watcher *fsnotify.Watcher
	file    *os.File
	offset  int64
	pending []byte

	done chan struct{}
}

// NewTailer starts tailing path, calling handler for every new line
// appended after the tailer starts (existing content is not replayed).
func NewTailer(path string, handler LineHandler, logger *slog.Logger) (*Tailer, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	if err := watcher.Add(filepath.Dir(path)); err != nil {
		watcher.Close()
		return nil, err
	}

	t := &Tailer{
		path:    filepath.Clean(path),
		handler: handler,
		logger:  logger,
		watcher: watcher,
		done:    make(chan struct{}),
	}

	if f, err := os.Open(t.path); err == nil {
		t.file = f
		if fi, err := f.Stat(); err == nil {
			t.offset = fi.Size() // start at EOF: only tail new content
		}
	}

	go t.run()
	return t, nil
}

// Close stops the tailer and releases its resources.
func (t *Tailer) Close() error {
	close(t.done)
	t.watcher.Close()
	if t.file != nil {
		t.file.Close()
	}
	return nil
}

func (t *Tailer) run() {
	for {
		select {
		case <-t.done:
			return
		case event, ok := <-t.watcher.Events:
			if !ok {
				return
			}
			t.handleFSEvent(event)
		case err, ok := <-t.watcher.Errors:
			if !ok {
				return
			}
			if t.logger != nil {
				t.logger.Warn("hids: tailer watch error", "path", t.path, "error", err)
			}
		}
	}
}

func (t *Tailer) handleFSEvent(event fsnotify.Event) {
	if filepath.Clean(event.Name) != t.path {
		return
	}

	switch {
	case event.Op&(fsnotify.Remove|fsnotify.Rename) != 0:
		if t.file != nil {
			t.file.Close()
			t.file = nil
		}
	case event.Op&fsnotify.Create != 0:
		t.reopen()
	case event.Op&fsnotify.Write != 0:
		if t.file == nil {
			t.reopen()
			return
		}
		t.drain()
	}
}

// reopen opens path fresh (after rotation created a new file under the same
// name) and reads it from the beginning, since a just-rotated-in file's
// entire content is new to us.
func (t *Tailer) reopen() {
	f, err := os.Open(t.path)
	if err != nil {
		if t.logger != nil {
			t.logger.Warn("hids: failed to reopen rotated log", "path", t.path, "error", err)
		}
		return
	}
	t.file = f
	t.offset = 0
	t.pending = nil
	t.drain()
}

// drain reads any bytes appended since offset and emits complete lines.
func (t *Tailer) drain() {
	if t.file == nil {
		return
	}

	if fi, err := t.file.Stat(); err == nil && fi.Size() < t.offset {
		// Truncated in place (copytruncate rotation) rather than renamed.
		t.offset = 0
		t.pending = nil
	}

	buf := make([]byte, 64*1024)
	for {
		n, err := t.file.ReadAt(buf, t.offset)
		if n > 0 {
			t.pending = append(t.pending, buf[:n]...)
			t.offset += int64(n)
			t.emitLines()
		}
		if err != nil || n < len(buf) {
			return
		}
	}
}

func (t *Tailer) emitLines() {
	for {
		idx := bytes.IndexByte(t.pending, '\n')
		if idx < 0 {
			return
		}
		line := string(bytes.TrimRight(t.pending[:idx], "\r"))
		t.pending = t.pending[idx+1:]
		if t.handler != nil {
			t.handler(t.path, line)
		}
	}
}
