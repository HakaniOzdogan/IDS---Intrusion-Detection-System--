// Command idsctl is a small CLI for querying a running idsd's HTTP API —
// status, recent events/alerts, loaded rules, and health — without needing
// curl + manual JSON formatting. It talks to the same /api/* and
// /healthz-style endpoints the panel uses (see internal/webapi), so it
// works identically against mock data (idsd not fully configured yet) or a
// real pipeline.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	fs := flagSet()
	cmd := os.Args[1]
	args := os.Args[2:]
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
	addr := strings.TrimRight(*addrFlag, "/")

	var err error
	switch cmd {
	case "status":
		err = showStatus(addr)
	case "events":
		err = showEvents(addr, *limitFlag)
	case "alerts":
		err = showAlerts(addr, *limitFlag)
	case "rules":
		err = showRules(addr)
	case "health":
		err = showHealth(addr)
	case "-h", "--help", "help":
		usage()
		return
	default:
		fmt.Fprintf(os.Stderr, "idsctl: unknown command %q\n\n", cmd)
		usage()
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "idsctl: %v\n", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `idsctl - query a running idsd

Usage:
  idsctl <command> [-addr http://localhost:8090] [-limit N]

Commands:
  status   Show sensor/alert summary (GET /api/status)
  events   List recent events (GET /api/events)
  alerts   List recent alerts (GET /api/alerts)
  rules    List loaded signature rules (GET /api/rules)
  health   Check /healthz and /readyz

Flags:
  -addr string   idsd API base URL (default "http://localhost:8090")
  -limit int     max rows to print for events/alerts (default 20, 0 = all)
`)
}

func httpGetJSON(url string, out any) error {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("request to %s failed: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("%s returned %d: %s", url, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
