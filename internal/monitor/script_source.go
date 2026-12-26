package monitor

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/xmhrnx/serverus/internal/transport"
)

// ScriptSource samples a remote server by running a script over the
// connection. OS is the server's, as runtime.GOOS names it; "" is Linux.
type ScriptSource struct {
	Exec transport.Executor
	OS   string
}

// ErrUnsupportedOS is returned by ScriptSource when the server is none
// of the systems it has a probe for.
var ErrUnsupportedOS = errors.New("resource monitoring needs a Linux, macOS or Windows server")

// Sample runs the probe and parses its output.
func (s ScriptSource) Sample(ctx context.Context) (Reading, error) {
	command, parse := probeScript, parseProbe
	switch s.OS {
	case "darwin":
		command, parse = macProbe, parseMacProbe
	case "windows":
		command, parse = transport.PowerShell(windowsProbe), parseWindowsProbe
	}
	out, err := s.Exec.Run(ctx, command)
	if err != nil {
		return Reading{}, err
	}
	if msg := strings.TrimSpace(string(out.Stderr)); out.ExitCode != 0 && msg != "" && len(out.Stdout) == 0 {
		return Reading{}, errors.New(msg)
	}
	return parse(string(out.Stdout), time.Now())
}

// parseProbe turns the probe's output into a Reading.
func parseProbe(out string, now time.Time) (Reading, error) {
	sec := splitSections(out)
	if _, ok := sec["end"]; !ok || len(sec["stat"]) == 0 {
		if strings.TrimSpace(out) == "" {
			return Reading{}, errors.New("the server returned no data")
		}
		return Reading{}, ErrUnsupportedOS
	}
	r := Reading{Time: now}
	r.System = parseSystem(sec)
	r.CPU, r.Cores = parseCPU(sec["stat"])
	r.System.Cores = len(r.Cores)
	r.Memory = parseMemory(sec["meminfo"])
	r.Load = parseLoad(sec["loadavg"])
	r.Disks = parseDF(sec["df"])
	r.DiskIO = parseDiskStats(sec["diskstats"])
	r.Net = parseNetDev(sec["netdev"])
	r.Sensors = parseSensors(sec["hwmon"], sec["thermal"])
	r.Processes = parseCount(sec["procs"])
	return r, nil
}
