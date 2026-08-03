package hids

import (
	"log/slog"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
)

// FIMChangeHandler is called whenever Baseline.Check detects drift on a
// watched path.
type FIMChangeHandler func(path, changeType string, old, current FileState)

// FIMWatcher watches a set of files for integrity drift, event-driven via
// fsnotify rather than polling. Like Tailer, it watches each file's parent
// directory instead of the file itself so rename/recreate is still seen.
type FIMWatcher struct {
	baseline *Baseline
	paths    map[string]bool // path -> watched, for fast filtering of fsnotify events
	handler  FIMChangeHandler
	logger   *slog.Logger

	watcher *fsnotify.Watcher
	done    chan struct{}
}

// NewFIMWatcher establishes a baseline over paths and starts watching them.
func NewFIMWatcher(paths []string, handler FIMChangeHandler, logger *slog.Logger) (*FIMWatcher, error) {
	baseline, err := NewBaseline(paths)
	if err != nil {
		return nil, err
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	dirs := map[string]bool{}
	watched := map[string]bool{}
	for _, p := range paths {
		clean := filepath.Clean(p)
		watched[clean] = true
		dirs[filepath.Dir(clean)] = true
	}
	for dir := range dirs {
		if err := watcher.Add(dir); err != nil {
			watcher.Close()
			return nil, err
		}
	}

	w := &FIMWatcher{
		baseline: baseline,
		paths:    watched,
		handler:  handler,
		logger:   logger,
		watcher:  watcher,
		done:     make(chan struct{}),
	}
	go w.run()
	return w, nil
}

// Close stops watching.
func (w *FIMWatcher) Close() error {
	close(w.done)
	return w.watcher.Close()
}

func (w *FIMWatcher) run() {
	for {
		select {
		case <-w.done:
			return
		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}
			w.handleFSEvent(event)
		case err, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			if w.logger != nil {
				w.logger.Warn("hids: fim watch error", "error", err)
			}
		}
	}
}

func (w *FIMWatcher) handleFSEvent(event fsnotify.Event) {
	path := filepath.Clean(event.Name)
	if !w.paths[path] {
		return
	}

	changeType, old, current, changed, err := w.baseline.Check(path)
	if err != nil {
		if w.logger != nil {
			w.logger.Warn("hids: fim check failed", "path", path, "error", err)
		}
		return
	}
	if changed && w.handler != nil {
		w.handler(path, changeType, old, current)
	}
}
