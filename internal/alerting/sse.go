package alerting

import (
	"sync"

	"github.com/Hakan/go-ids/internal/core"
)

// SSENotifier fans Alerts out to any number of subscribers (an HTTP
// handler streaming Server-Sent Events to the panel, in the wiring Faz 9
// does). It's the Alert-side counterpart of core.EventBus.
type SSENotifier struct {
	mu          sync.RWMutex
	subscribers []chan core.Alert
	bufferSize  int
}

// NewSSENotifier builds an SSENotifier whose per-subscriber channels are
// buffered to bufferSize.
func NewSSENotifier(bufferSize int) *SSENotifier {
	if bufferSize <= 0 {
		bufferSize = 1
	}
	return &SSENotifier{bufferSize: bufferSize}
}

// Subscribe registers a new listener, typically one per connected panel
// client.
func (n *SSENotifier) Subscribe() <-chan core.Alert {
	ch := make(chan core.Alert, n.bufferSize)
	n.mu.Lock()
	n.subscribers = append(n.subscribers, ch)
	n.mu.Unlock()
	return ch
}

// Notify implements core.Notifier, fanning a out to every subscriber. A
// full subscriber buffer means that alert is dropped for that subscriber
// only — a slow panel client must never block alert delivery to everyone
// else.
func (n *SSENotifier) Notify(a core.Alert) error {
	n.mu.RLock()
	defer n.mu.RUnlock()
	for _, ch := range n.subscribers {
		select {
		case ch <- a:
		default:
		}
	}
	return nil
}
