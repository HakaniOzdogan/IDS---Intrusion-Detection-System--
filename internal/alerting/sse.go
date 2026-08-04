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
	subscribers map[int]chan core.Alert
	nextID      int
	bufferSize  int
}

// NewSSENotifier builds an SSENotifier whose per-subscriber channels are
// buffered to bufferSize.
func NewSSENotifier(bufferSize int) *SSENotifier {
	if bufferSize <= 0 {
		bufferSize = 1
	}
	return &SSENotifier{bufferSize: bufferSize, subscribers: make(map[int]chan core.Alert)}
}

// Subscribe registers a new listener, typically one per connected panel
// client, and returns its channel plus an unsubscribe function. Callers
// must call it when the client disconnects — see core.EventBus.Subscribe's
// doc comment for why (same reasoning, same leak if skipped).
func (n *SSENotifier) Subscribe() (<-chan core.Alert, func()) {
	ch := make(chan core.Alert, n.bufferSize)

	n.mu.Lock()
	id := n.nextID
	n.nextID++
	n.subscribers[id] = ch
	n.mu.Unlock()

	unsubscribe := func() {
		n.mu.Lock()
		defer n.mu.Unlock()
		if ch, ok := n.subscribers[id]; ok {
			delete(n.subscribers, id)
			close(ch)
		}
	}
	return ch, unsubscribe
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
