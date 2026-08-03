package alerting

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Hakan/go-ids/internal/core"
)

func TestWebhookNotifierSendsJSONPayload(t *testing.T) {
	var received core.Alert
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", r.Header.Get("Content-Type"))
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("decode payload: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	n := NewWebhookNotifier(srv.URL)
	a := core.Alert{ID: "alert-1", Title: "Test alert", Severity: core.SeverityHigh}
	if err := n.Notify(a); err != nil {
		t.Fatalf("Notify: %v", err)
	}
	if received.ID != a.ID || received.Title != a.Title {
		t.Fatalf("received = %+v, want %+v", received, a)
	}
}

func TestWebhookNotifierReturnsErrorOnNon2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	n := NewWebhookNotifier(srv.URL)
	if err := n.Notify(core.Alert{ID: "alert-1"}); err == nil {
		t.Fatal("expected an error for a 500 response")
	}
}
