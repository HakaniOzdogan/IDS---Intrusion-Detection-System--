package webapi

// dataSource is what Server's handlers actually read from. mockStore
// (Faz 1, seeded fake data) and realSource (backed by the real pipeline's
// storage + EventBus, see cmd/idsd/wiring.go) both implement it, so the
// handlers themselves don't need to know or care which one is in use.
type dataSource interface {
	Status() Status
	Events() []Event
	Alerts() []Alert
	Rules() []Rule
	// SubscribeEvents returns a channel of newly-arriving Events plus an
	// unsubscribe function the caller must invoke when done (typically:
	// when the SSE client disconnects) to release the subscription.
	SubscribeEvents() (<-chan Event, func())
}
