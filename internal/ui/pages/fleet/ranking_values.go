package fleet

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/ui/format"
	"github.com/xmhrnx/serverus/internal/ui/theme"
)

func cpuEntry(r row) entry {
	v := r.snap.CPUPercent
	detail := fmt.Sprintf("Load %.2f", r.snap.Load[0])
	if r.snap.System.NoLoad {
		detail = format.Count(r.snap.System.Cores, "core", "cores")
	}
	return entry{value: v, percent: v, label: format.Percent(v), detail: detail, color: theme.Level(v)}
}

func memoryEntry(r row) entry {
	v := r.snap.MemPercent
	return entry{value: v, percent: v, label: format.Percent(v), detail: format.Bytes(r.snap.Memory.Used()) + " of " + format.Bytes(r.snap.Memory.Total), color: theme.Level(v)}
}

func diskEntry(r row) entry {
	d, ok := fullestDisk(r.snap)
	if !ok {
		return entry{value: -1}
	}
	v := d.Percent()
	return entry{value: v, percent: v, label: format.Percent(v), detail: d.Mount + " · " + format.Bytes(d.Free) + " free", color: theme.Level(v)}
}

func temperatureEntry(r row) entry {
	hot, ok := r.snap.HottestSensor()
	if !ok {
		return entry{value: -1}
	}
	crit := hot.Critical
	if crit <= 0 {
		crit = 100
	}
	return entry{value: hot.Celsius, percent: hot.Celsius / crit * 100, label: format.Celsius(hot.Celsius), detail: hot.Name,
		color: []giode.Color{theme.Success, theme.Warning, theme.Danger}[hot.Level()]}
}

func (p *Page) networkEntries() []entry {
	rows := liveRows(p.rows())
	top := 1.0
	for _, r := range rows {
		top = max(top, r.snap.NetRxRate+r.snap.NetTxRate)
	}
	return p.entries(func(r row) entry {
		v := r.snap.NetRxRate + r.snap.NetTxRate
		return entry{value: v, percent: v / top * 100, label: format.Rate(v),
			detail: "↓ " + format.Rate(r.snap.NetRxRate) + "  ↑ " + format.Rate(r.snap.NetTxRate), color: theme.Info}
	})
}
