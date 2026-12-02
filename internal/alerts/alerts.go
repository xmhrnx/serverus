// Package alerts decides when a server's readings deserve a
// notification: a reading past its limit for two samples in a row, said
// once, and said again only after it has come back down.
package alerts

import (
	"fmt"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/monitor"
)

// Alert is something to tell the user.
type Alert struct {
	Server string
	Title  string
	Body   string
}

// margin is how far below its limit a reading must fall to count as
// recovered, so a value hovering at the limit doesn't alert over and
// over.
const margin = 5

// Watch remembers, per server, which limits are crossed.
type Watch struct {
	over map[string]int  // server + metric: samples in a row past the limit
	said map[string]bool // server + metric: already notified
}

// New returns an empty watch.
func New() *Watch { return &Watch{over: map[string]int{}, said: map[string]bool{}} }

// Check looks at one server's latest snapshot and returns what to say.
func (w *Watch) Check(server string, s monitor.Snapshot, lim domain.Alerts) []Alert {
	if !lim.Enabled {
		return nil
	}
	var out []Alert
	check := func(metric, what string, value, limit float64, unit string) {
		key := server + "\x00" + metric
		if limit <= 0 {
			return
		}
		switch {
		case value >= limit:
			w.over[key]++
			if w.over[key] >= 2 && !w.said[key] {
				w.said[key] = true
				out = append(out, Alert{Server: server, Title: server + ": " + what,
					Body: fmt.Sprintf("%s is at %.0f%s, past your limit of %.0f%s.", what, value, unit, limit, unit)})
			}
		case value < limit-margin:
			w.over[key] = 0
			w.said[key] = false
		}
	}
	check("cpu", "CPU", s.CPUPercent, lim.CPU, "%")
	check("memory", "Memory", s.MemPercent, lim.Memory, "%")
	for _, d := range s.Disks {
		check("disk:"+d.Mount, "Disk "+d.Mount, d.Percent(), lim.Disk, "%")
	}
	if hot, ok := s.HottestSensor(); ok {
		check("temperature", "Temperature", hot.Celsius, lim.Temperature, "°C")
	}
	return out
}
