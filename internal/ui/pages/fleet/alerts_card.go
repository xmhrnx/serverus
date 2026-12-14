package fleet

import (
	"fmt"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/session"
	"github.com/xmhrnx/serverus/internal/transport"
	"github.com/xmhrnx/serverus/internal/ui/format"
)

// alert is something on a server that needs a look.
type alert struct {
	server  domain.Server
	danger  bool
	message string
}

// Thresholds, in percent: warning, then danger.
const (
	warnAt   = 80
	dangerAt = 90
)

// alertsFor lists what needs attention: failed connections, and busy
// CPUs, full memory, full disks and hot sensors on connected servers.
func alertsFor(rows []row) []alert {
	var out []alert
	level := func(r row, what string, v float64) {
		switch {
		case v >= dangerAt:
			out = append(out, alert{r.server, true, fmt.Sprintf("%s at %s", what, format.Percent(v))})
		case v >= warnAt:
			out = append(out, alert{r.server, false, fmt.Sprintf("%s at %s", what, format.Percent(v))})
		}
	}
	for _, r := range rows {
		if r.state == session.Failed {
			msg := "Couldn't connect"
			if r.err != nil {
				msg = format.Sentence(transport.Explain(r.err).Error())
			}
			out = append(out, alert{r.server, true, msg})
			continue
		}
		if !r.live {
			continue
		}
		level(r, "CPU", r.snap.CPUPercent)
		level(r, "Memory", r.snap.MemPercent)
		for _, d := range r.snap.Disks {
			level(r, "Disk "+d.Mount, d.Percent())
		}
		if hot, ok := r.snap.HottestSensor(); ok && hot.Level() > 0 {
			out = append(out, alert{r.server, hot.Level() == 2, fmt.Sprintf("%s at %s", hot.Name, format.Celsius(hot.Celsius))})
		}
	}
	return out
}
