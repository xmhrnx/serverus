package monitor

import (
	"unicode"
	"unicode/utf8"

	"github.com/shirou/gopsutil/v4/cpu"
)

func fromCPUStat(t cpu.TimesStat) CPUTimes {
	return CPUTimes{User: t.User, Nice: t.Nice, System: t.System, Idle: t.Idle, IOWait: t.Iowait, IRQ: t.Irq, SoftIRQ: t.Softirq, Steal: t.Steal}
}

func titleCase(s string) string {
	if s == "" {
		return s
	}
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}
