package webapi

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// mockStore holds in-memory mock data and simulates new events arriving so
// the frontend has something to render before real modules exist.
type mockStore struct {
	mu        sync.RWMutex
	events    []Event
	alerts    []Alert
	rules     []Rule
	startedAt time.Time
}

func newMockStore() *mockStore {
	s := &mockStore{startedAt: time.Now()}
	s.rules = seedRules()
	for i := 0; i < 30; i++ {
		s.events = append(s.events, randomEvent(time.Now().Add(-time.Duration(30-i)*time.Minute)))
	}
	for i := 0; i < 8; i++ {
		s.alerts = append(s.alerts, randomAlert(time.Now().Add(-time.Duration(8-i)*time.Hour), s.events))
	}
	return s
}

func seedRules() []Rule {
	return []Rule{
		{ID: "sig-001", Name: "SSH brute-force pattern", Protocol: "tcp/22", Severity: SeverityHigh, Enabled: true},
		{ID: "sig-002", Name: "Port scan (many ports, short window)", Protocol: "tcp", Severity: SeverityMedium, Enabled: true},
		{ID: "sig-003", Name: "Known malware C2 string", Protocol: "tcp/80", Severity: SeverityCritical, Enabled: true},
		{ID: "sig-004", Name: "FIM: critical file modified", Protocol: "host", Severity: SeverityHigh, Enabled: true},
		{ID: "sig-005", Name: "DNS tunneling heuristic", Protocol: "udp/53", Severity: SeverityMedium, Enabled: false},
	}
}

var eventTypes = []struct {
	source   string
	kind     string
	severity Severity
}{
	{"nids", "port_scan", SeverityMedium},
	{"nids", "malformed_packet", SeverityLow},
	{"nids", "dns_query", SeverityLow},
	{"hids", "ssh_login_fail", SeverityMedium},
	{"hids", "fim_change", SeverityHigh},
	{"hids", "auth_success", SeverityLow},
}

func randomEvent(ts time.Time) Event {
	t := eventTypes[rand.Intn(len(eventTypes))]
	return Event{
		ID:        fmt.Sprintf("evt-%d", ts.UnixNano()),
		Timestamp: ts,
		Source:    t.source,
		Type:      t.kind,
		Severity:  t.severity,
		SourceIP:  randomIP(),
		DestIP:    randomIP(),
		Metadata:  map[string]any{"mock": true},
	}
}

func randomAlert(ts time.Time, pool []Event) Alert {
	n := 1 + rand.Intn(3)
	ids := make([]string, 0, n)
	for i := 0; i < n && len(pool) > 0; i++ {
		ids = append(ids, pool[rand.Intn(len(pool))].ID)
	}
	sev := []Severity{SeverityLow, SeverityMedium, SeverityHigh, SeverityCritical}[rand.Intn(4)]
	return Alert{
		ID:          fmt.Sprintf("alt-%d", ts.UnixNano()),
		Timestamp:   ts,
		Title:       "Şüpheli aktivite tespit edildi",
		Description: "Korelasyon motoru bu event'leri ilişkilendirdi (mock veri).",
		Severity:    sev,
		Score:       rand.Float64() * 100,
		RuleID:      seedRules()[rand.Intn(len(seedRules()))].ID,
		EventIDs:    ids,
	}
}

func randomIP() string {
	return fmt.Sprintf("192.168.1.%d", rand.Intn(254)+1)
}

func (s *mockStore) Status() Status {
	s.mu.RLock()
	defer s.mu.RUnlock()
	breakdown := map[string]int{}
	for _, a := range s.alerts {
		breakdown[string(a.Severity)]++
	}
	return Status{
		ActiveSensors:     2,
		AlertsLast24h:     len(s.alerts),
		SeverityBreakdown: breakdown,
		UptimeSeconds:     int64(time.Since(s.startedAt).Seconds()),
	}
}

func (s *mockStore) Events() []Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Event, len(s.events))
	copy(out, s.events)
	return out
}

func (s *mockStore) Alerts() []Alert {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Alert, len(s.alerts))
	copy(out, s.alerts)
	return out
}

func (s *mockStore) Rules() []Rule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Rule, len(s.rules))
	copy(out, s.rules)
	return out
}

// pushRandomEvent appends a freshly generated event and returns it — used by
// SubscribeEvents to simulate live traffic.
func (s *mockStore) pushRandomEvent() Event {
	e := randomEvent(time.Now())
	s.mu.Lock()
	s.events = append(s.events, e)
	if len(s.events) > 200 {
		s.events = s.events[len(s.events)-200:]
	}
	s.mu.Unlock()
	return e
}

// SubscribeEvents implements dataSource: a new mock event every 2 seconds
// until the returned unsubscribe function is called.
func (s *mockStore) SubscribeEvents() (<-chan Event, func()) {
	ch := make(chan Event, 16)
	done := make(chan struct{})
	var closeOnce sync.Once

	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				select {
				case ch <- s.pushRandomEvent():
				default:
				}
			}
		}
	}()

	return ch, func() { closeOnce.Do(func() { close(done) }) }
}
