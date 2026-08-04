package core

import "sync"

// EventBus fans a single stream of Events out to any number of subscribers.
// Modules publish Events they produce (nids, hids) and subscribe to consume
// them (detection, storage, ...) without depending on each other directly.
type EventBus struct {
	mu          sync.RWMutex
	subscribers map[int]chan Event
	nextID      int
	bufferSize  int
}

// NewEventBus creates an EventBus whose per-subscriber channels are buffered
// to bufferSize. A slow subscriber drops events past that buffer rather than
// blocking publishers — see Publish.
func NewEventBus(bufferSize int) *EventBus {
	if bufferSize <= 0 {
		bufferSize = 1
	}
	return &EventBus{bufferSize: bufferSize, subscribers: make(map[int]chan Event)}
}

// Subscribe registers a new listener and returns a channel of Events plus
// an unsubscribe function. Callers whose subscription is scoped to
// something shorter-lived than the bus itself (a panel client's SSE
// connection, in particular) must call the returned function when done —
// otherwise every connect/disconnect cycle leaks a channel and, since
// Publish holds the bus lock while iterating subscribers, slowly costs
// more per Publish call forever. The channel is also closed when Close is
// called on the bus.
func (b *EventBus) Subscribe() (<-chan Event, func()) {
	ch := make(chan Event, b.bufferSize)

	b.mu.Lock()
	id := b.nextID
	b.nextID++
	b.subscribers[id] = ch
	b.mu.Unlock()

	unsubscribe := func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if ch, ok := b.subscribers[id]; ok {
			delete(b.subscribers, id)
			close(ch)
		}
	}
	return ch, unsubscribe
}

// Publish fans e out to every subscriber. If a subscriber's buffer is full,
// the event is dropped for that subscriber rather than blocking the
// publisher — a stalled consumer must not stall packet/log ingestion.
func (b *EventBus) Publish(e Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, ch := range b.subscribers {
		select {
		case ch <- e:
		default:
		}
	}
}

// Close closes every subscriber channel. The bus must not be published to,
// or Subscribed/Unsubscribed from, after Close.
func (b *EventBus) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, ch := range b.subscribers {
		close(ch)
	}
	b.subscribers = make(map[int]chan Event)
}
