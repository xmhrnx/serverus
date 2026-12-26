package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"strings"
	"time"
)

// readMac searches the unified log. It reads as root when sudo needs no
// password, like the journal.
func (j Journal) readMac(ctx context.Context, q LogQuery) ([]LogEntry, error) {
	args := macLogArgs(q)
	script := fmt.Sprintf("{ sudo -n %s 2>/dev/null || %s; } | tail -n %d", args, args, q.Lines+1)
	out, err := run(ctx, j.Exec, "sh -c "+Quote(script))
	if err != nil {
		return nil, err
	}
	return parseMacLog(out), nil
}

func macLogArgs(q LogQuery) string {
	args := "log show --style ndjson"
	if d, ok := sinceDuration(q.Since); ok {
		args += fmt.Sprintf(" --last %dm", int(d.Minutes()))
	} else if q.Since == "today" {
		args += ` --start "$(date +%F)"`
	}
	if q.Priority < 0 || q.Priority >= 6 {
		args += " --info"
	}
	if q.Priority == 7 {
		args += " --debug"
	}
	var match []string
	if q.Priority >= 0 && q.Priority <= 4 { // it has no warnings
		match = append(match, "(messageType == error OR messageType == fault)")
	}
	if q.Unit != "" {
		u := predicateString(q.Unit)
		match = append(match, "(process == "+u+" OR subsystem == "+u+")")
	}
	if q.Grep != "" {
		match = append(match, "eventMessage CONTAINS[c] "+predicateString(q.Grep))
	}
	if len(match) > 0 {
		args += " --predicate " + Quote(strings.Join(match, " AND "))
	}
	return args
}

func predicateString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// sinceDuration reads the "15 minutes ago" of a LogQuery; ok is false
// for "today" and "".
func sinceDuration(since string) (time.Duration, bool) {
	var n int
	var unit string
	if _, err := fmt.Sscanf(since, "%d %s ago", &n, &unit); err != nil || n <= 0 {
		return 0, false
	}
	switch strings.TrimSuffix(unit, "s") {
	case "minute":
		return time.Duration(n) * time.Minute, true
	case "hour":
		return time.Duration(n) * time.Hour, true
	case "day":
		return time.Duration(n) * 24 * time.Hour, true
	}
	return 0, false
}

func parseMacLog(out string) []LogEntry {
	var entries []LogEntry
	for line := range strings.SplitSeq(out, "\n") {
		var raw struct {
			Time      string `json:"timestamp"`
			Type      string `json:"messageType"`
			Message   string `json:"eventMessage"`
			Process   string `json:"processImagePath"`
			Subsystem string `json:"subsystem"`
		}
		// The last line is a summary without a time.
		if json.Unmarshal([]byte(line), &raw) != nil || raw.Time == "" {
			continue
		}
		e := LogEntry{Priority: 5, Source: path.Base(raw.Process), Unit: raw.Subsystem, Message: raw.Message}
		if t, err := time.Parse("2006-01-02 15:04:05.999999-0700", raw.Time); err == nil {
			e.Time = t
		}
		switch raw.Type {
		case "Fault":
			e.Priority = 2
		case "Error":
			e.Priority = 3
		case "Info":
			e.Priority = 6
		case "Debug":
			e.Priority = 7
		}
		entries = append(entries, e)
	}
	return entries
}
