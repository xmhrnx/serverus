package ops

import (
	"context"
	"fmt"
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
	Unit     string // a systemd unit, a macOS process or subsystem, a Windows event source, or ""
	Grep     string // a pattern the message matches, or ""
	Since    string // journalctl's --since: "1 hour ago", "today", or ""
}

// Journal reads the system's log: systemd's journal, macOS's unified log
// or Windows' event logs. OS is the server's, as runtime.GOOS names it;
// "" is Linux.
type Journal struct {
	Exec transport.Executor
	OS   string
}

// Read returns the matching entries, oldest first. It reads as root when
// sudo needs no password, to include every service's messages, and as
// the user otherwise; it never asks.
func (j Journal) Read(ctx context.Context, q LogQuery) ([]LogEntry, error) {
	if q.Lines <= 0 {
		q.Lines = 300
	}
	switch j.OS {
	case "darwin":
		return j.readMac(ctx, q)
	case "windows":
		return j.readWindows(ctx, q)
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

// PriorityName is a journal priority's name.
func PriorityName(p int) string {
	names := []string{"emergency", "alert", "critical", "error", "warning", "notice", "info", "debug"}
	if p < 0 || p >= len(names) {
		return "info"
	}
	return names[p]
}
