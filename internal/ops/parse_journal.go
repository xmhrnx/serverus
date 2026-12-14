package ops

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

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
