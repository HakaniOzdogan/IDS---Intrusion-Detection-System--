package core

// Parser turns a raw payload (a captured packet, a log line, ...) into a
// standard Event. Each module (nids, hids) implements its own Parser.
type Parser interface {
	Parse(raw []byte) (Event, error)
}

// Detector evaluates a single Event and returns zero or more Alerts. Both
// signature-based and anomaly-based detection engines implement this.
type Detector interface {
	Detect(e Event) ([]Alert, error)
}

// Notifier delivers an Alert to an external channel (console, webhook,
// SSE, email, ...).
type Notifier interface {
	Notify(a Alert) error
}

// EventFilter narrows a Query to a subset of stored Events. All fields are
// optional; a zero value on a field means "no filter on that field".
type EventFilter struct {
	Source   Source
	Type     string
	Severity Severity
	SourceIP string
}

// Storer persists Events and answers filtered queries over them.
type Storer interface {
	Save(e Event) error
	Query(filter EventFilter) ([]Event, error)
}
