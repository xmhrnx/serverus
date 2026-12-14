package fleet

import (
	"github.com/xmhrnx/serverus/internal/ui/format"
)

// historyLines is how many servers a history chart draws.
const historyLines = 8

func cpuValue(r row) string { return format.Percent(r.snap.CPUPercent) }

func memValue(r row) string { return format.Percent(r.snap.MemPercent) }
