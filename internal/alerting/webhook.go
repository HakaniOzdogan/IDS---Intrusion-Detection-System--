package alerting

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Hakan/go-ids/internal/core"
)

// WebhookNotifier POSTs each Alert as JSON to a configured URL (Slack,
// Discord, or any generic HTTP endpoint that accepts a JSON body).
type WebhookNotifier struct {
	url    string
	client *http.Client
}

// NewWebhookNotifier builds a WebhookNotifier posting to url with a bounded
// request timeout — an alerting path must never hang the whole pipeline
// waiting on a slow or dead external endpoint.
func NewWebhookNotifier(url string) *WebhookNotifier {
	return &WebhookNotifier{
		url:    url,
		client: &http.Client{Timeout: 5 * time.Second},
	}
}

// Notify implements core.Notifier.
func (n *WebhookNotifier) Notify(a core.Alert) error {
	body, err := json.Marshal(a)
	if err != nil {
		return fmt.Errorf("alerting: marshaling webhook payload: %w", err)
	}

	resp, err := n.client.Post(n.url, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("alerting: webhook request to %q: %w", n.url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("alerting: webhook %q returned status %d", n.url, resp.StatusCode)
	}
	return nil
}
