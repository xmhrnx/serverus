package ops

import (
	"encoding/json"
	"time"
)

// parseTimers reads systemctl list-timers' JSON.
func parseTimers(out string) []Timer {
	var raw []struct {
		Next      int64  `json:"next"`
		Last      int64  `json:"last"`
		Unit      string `json:"unit"`
		Activates string `json:"activates"`
	}
	if json.Unmarshal([]byte(out), &raw) != nil {
		return nil
	}
	when := func(us int64) string {
		if us <= 0 {
			return ""
		}
		return time.UnixMicro(us).Format("Mon 2 Jan 15:04")
	}
	timers := make([]Timer, 0, len(raw))
	for _, r := range raw {
		timers = append(timers, Timer{Unit: r.Unit, Activates: r.Activates, Next: when(r.Next), Last: when(r.Last)})
	}
	return timers
}
