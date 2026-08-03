package core

import "sync"

// EventBus fans a single stream of Events out to any number of subscribers.
// Modules publish Events they produce (nids, hids) and subscribe to consume
// them (detection, storage, ...) without depending on each other directly.
type EventBus struct {
	mu          sync.RWMutex
	subscribers []chan Event
	bufferSize  int
}

// NewEventBus creates an EventBus whose per-subscriber channels are buffered
// to bufferSize. A slow subscriber drops events past that buffer rather than
// blocking publishers — see Publish.
func NewEventBus(bufferSize int) *EventBus {
	if bufferSize <= 0 {
		bufferSize = 1
	}
	return &EventBus{bufferSize: bufferSize}
}

// Subscribe registers a new listener and returns a channel of Events. The
// channel is closed when Close is called on the bus.
func (b *EventBus) Subscribe() <-chan Event {
	ch := make(chan Event, b.bufferSize)
	b.mu.Lock()
	b.subscribers = append(b.subscribers, ch)
	b.mu.Unlock()
	return ch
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

// Close closes every subscriber channel. The bus must not be published to
// after Close.
func (b *EventBus) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, ch := range b.subscribers {
		close(ch)
	}
	b.subscribers = nil
}
