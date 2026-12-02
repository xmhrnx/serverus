package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/xmhrnx/serverus/internal/transport"
)

// LogEntry is one line of the system journal.
type LogEntry struct {
	Time     time.Time
	Priority int // 0 emergency ... 7 debug
	Source   string
	Unit     string
	Message  string
}

// LogQuery filters the journal.
type LogQuery struct {
	Lines    int    // the newest this many; 0 is 300
	Priority int    // the most verbose priority to include, 0-7; -1 for all
	Unit     string // a systemd unit, or ""
	Grep     string // a pattern the message matches, or ""
	Since    string // journalctl's --since: "1 hour ago", "today", or ""
}

// Journal reads a Linux server's systemd journal.
type Journal struct {
	Exec transport.Executor
}

// Read returns the matching entries, oldest first. It reads as root when
// sudo needs no password, to include every service's messages, and as
// the user otherwise; it never asks.
func (j Journal) Read(ctx context.Context, q LogQuery) ([]LogEntry, error) {
	if q.Lines <= 0 {
		q.Lines = 300
	}
	args := fmt.Sprintf("journalctl --no-pager -o json -n %d", q.Lines)
	if q.Priority >= 0 && q.Priority <= 7 {
		args += fmt.Sprintf(" -p %d", q.Priority)
	}
	if q.Unit != "" {
		args += " -u " + Quote(q.Unit)
	}
	if q.Grep != "" {
		args += " -g " + Quote(q.Grep) + " --case-sensitive=false"
	}
	if q.Since != "" {
		args += " --since " + Quote(q.Since)
	}
	script := `command -v journalctl >/dev/null || { echo NOSYSTEMD; exit 0; }
sudo -n ` + args + ` 2>/dev/null || ` + args
	out, err := run(ctx, j.Exec, "sh -c "+Quote(script))
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(strings.TrimSpace(out), "NOSYSTEMD") {
		return nil, ErrNoSystemd
	}
	return parseJournal(out), nil
}

// parseJournal reads journalctl's JSON lines.
func parseJournal(out string) []LogEntry {
	var entries []LogEntry
	for _, line := range strings.Split(out, "\n") {
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var raw map[string]json.RawMessage
		if json.Unmarshal([]byte(line), &raw) != nil {
			continue
		}
		e := LogEntry{Priority: 6}
		if us, err := strconv.ParseInt(jsonString(raw["__REALTIME_TIMESTAMP"]), 10, 64); err == nil {
			e.Time = time.UnixMicro(us)
		}
		if p, err := strconv.Atoi(jsonString(raw["PRIORITY"])); err == nil {
			e.Priority = p
		}
		e.Source = jsonString(raw["SYSLOG_IDENTIFIER"])
		if e.Source == "" {
			e.Source = jsonString(raw["_COMM"])
		}
		e.Unit = jsonString(raw["_SYSTEMD_UNIT"])
		e.Message = jsonString(raw["MESSAGE"])
		entries = append(entries, e)
	}
	return entries
}

// jsonString reads a journal field: a string, or an array of bytes for
// a message that isn't valid UTF-8.
func jsonString(v json.RawMessage) string {
	if len(v) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(v, &s) == nil {
		return s
	}
	var b []byte
	var ints []int
	if json.Unmarshal(v, &ints) == nil {
		for _, i := range ints {
			b = append(b, byte(i))
		}
		return strings.ToValidUTF8(string(b), "?")
	}
	return ""
}

// PriorityName is a journal priority's name.
func PriorityName(p int) string {
	names := []string{"emergency", "alert", "critical", "error", "warning", "notice", "info", "debug"}
	if p < 0 || p >= len(names) {
		return "info"
	}
	return names[p]
}
