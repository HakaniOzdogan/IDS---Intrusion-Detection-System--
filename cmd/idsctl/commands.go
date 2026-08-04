package main

import (
	"fmt"
	"net/http"
	"os"
	"text/tabwriter"
	"time"

	"github.com/Hakan/go-ids/internal/webapi"
)

func newTabwriter() *tabwriter.Writer {
	return tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
}

func showStatus(addr string) error {
	var status webapi.Status
	if err := httpGetJSON(addr+"/api/status", &status); err != nil {
		return err
	}

	fmt.Printf("Active sensors:   %d\n", status.ActiveSensors)
	fmt.Printf("Alerts (24h):     %d\n", status.AlertsLast24h)
	fmt.Printf("Uptime:           %s\n", (time.Duration(status.UptimeSeconds) * time.Second).String())
	if len(status.SeverityBreakdown) == 0 {
		fmt.Println("Severity breakdown: (none)")
		return nil
	}
	fmt.Println("Severity breakdown:")
	for _, sev := range []string{"critical", "high", "medium", "low"} {
		if n, ok := status.SeverityBreakdown[sev]; ok {
			fmt.Printf("  %-10s %d\n", sev, n)
		}
	}
	return nil
}

func showEvents(addr string, limit int) error {
	var events []webapi.Event
	if err := httpGetJSON(addr+"/api/events", &events); err != nil {
		return err
	}
	events = truncate(events, limit)

	w := newTabwriter()
	fmt.Fprintln(w, "TIME\tSOURCE\tTYPE\tSEVERITY\tSRC IP\tDST IP")
	for _, e := range events {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n",
			e.Timestamp.Format("15:04:05"), e.Source, e.Type, e.Severity, e.SourceIP, e.DestIP)
	}
	return w.Flush()
}

func showAlerts(addr string, limit int) error {
	var alerts []webapi.Alert
	if err := httpGetJSON(addr+"/api/alerts", &alerts); err != nil {
		return err
	}
	alerts = truncate(alerts, limit)

	w := newTabwriter()
	fmt.Fprintln(w, "TIME\tTITLE\tSEVERITY\tSCORE\tRULE")
	for _, a := range alerts {
		fmt.Fprintf(w, "%s\t%s\t%s\t%.1f\t%s\n",
			a.Timestamp.Format("15:04:05"), a.Title, a.Severity, a.Score, a.RuleID)
	}
	return w.Flush()
}

func showRules(addr string) error {
	var rules []webapi.Rule
	if err := httpGetJSON(addr+"/api/rules", &rules); err != nil {
		return err
	}

	w := newTabwriter()
	fmt.Fprintln(w, "ID\tNAME\tPROTOCOL\tSEVERITY\tENABLED")
	for _, r := range rules {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%v\n", r.ID, r.Name, r.Protocol, r.Severity, r.Enabled)
	}
	return w.Flush()
}

func showHealth(addr string) error {
	client := &http.Client{}
	ok := true
	for _, path := range []string{"/healthz", "/readyz"} {
		resp, err := client.Get(addr + path)
		if err != nil {
			fmt.Printf("%-10s ERROR: %v\n", path, err)
			ok = false
			continue
		}
		resp.Body.Close()
		status := "OK"
		if resp.StatusCode != http.StatusOK {
			status = fmt.Sprintf("FAIL (%d)", resp.StatusCode)
			ok = false
		}
		fmt.Printf("%-10s %s\n", path, status)
	}
	if !ok {
		os.Exit(1)
	}
	return nil
}

func truncate[T any](items []T, limit int) []T {
	if limit <= 0 || len(items) <= limit {
		return items
	}
	return items[:limit]
}
