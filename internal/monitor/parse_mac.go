package monitor

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// parseMacProbe turns macProbe's output into a Reading.
func parseMacProbe(out string, now time.Time) (Reading, error) {
	sec := splitSections(out)
	if _, ok := sec["end"]; !ok || len(sec["vmstat"]) == 0 {
		if strings.TrimSpace(out) == "" {
			return Reading{}, errors.New("the server returned no data")
		}
		return Reading{}, ErrUnsupportedOS
	}
	r := Reading{Time: now}
	r.System = parseSystem(map[string][]string{"host": sec["host"], "os": sec["os"]})
	if c := sec["cpuinfo"]; len(c) > 0 {
		r.System.Cores, _ = strconv.Atoi(strings.TrimSpace(c[len(c)-1]))
		if len(c) > 1 {
			r.System.CPUModel = strings.TrimSpace(c[0])
		}
	}
	r.System.Uptime = macUptime(sec["uptime"])
	if l := sec["loadavg"]; len(l) > 0 {
		r.Load = parseLoad([]string{strings.Trim(l[0], "{ }")})
	}
	r.Usage = macCPU(sec["top"])
	r.Memory = macMemory(sec["memsize"], sec["vmstat"], sec["swap"])
	r.Disks = macDisks(sec["df"], sec["mount"])
	r.DiskIO = macDiskIO(sec["ioreg"])
	r.Net = macNet(sec["netstat"])
	r.Processes = parseCount(sec["procs"])
	return r, nil
}

var bootSeconds = regexp.MustCompile(`sec = (\d+)`)

// macUptime reads the Mac's clock, then "{ sec = 1717000000, usec = 0 }",
// when it started.
func macUptime(lines []string) time.Duration {
	if len(lines) < 2 {
		return 0
	}
	now, err := strconv.ParseInt(strings.TrimSpace(lines[0]), 10, 64)
	m := bootSeconds.FindStringSubmatch(lines[1])
	if err != nil || m == nil {
		return 0
	}
	boot, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil || boot > now {
		return 0
	}
	return time.Duration(now-boot) * time.Second
}

var cpuIdle = regexp.MustCompile(`([\d.]+)% idle`)

// macCPU reads the last of top's lines, like "CPU usage: 5.26% user,
// 10.52% sys, 84.21% idle". macOS doesn't account for I/O wait.
func macCPU(lines []string) *CPUUsage {
	u := &CPUUsage{}
	if len(lines) == 0 {
		return u
	}
	if m := cpuIdle.FindStringSubmatch(lines[len(lines)-1]); m != nil {
		if idle, err := strconv.ParseFloat(m[1], 64); err == nil {
			u.Busy = percent(100-idle, 100)
		}
	}
	return u
}

var (
	vmPageSize = regexp.MustCompile(`page size of (\d+) bytes`)
	swapField  = regexp.MustCompile(`(total|free) = ([\d.]+)([KMGT])`)
)

// macMemory reads hw.memsize, vm_stat's page counts and vm.swapusage.
func macMemory(size, vmstat, swap []string) Memory {
	var m Memory
	if len(size) > 0 {
		m.Total, _ = strconv.ParseUint(strings.TrimSpace(size[0]), 10, 64)
	}
	page := uint64(4096)
	pages := map[string]uint64{}
	for _, line := range vmstat {
		if s := vmPageSize.FindStringSubmatch(line); s != nil {
			page, _ = strconv.ParseUint(s[1], 10, 64)
			continue
		}
		if k, v, ok := strings.Cut(line, ":"); ok {
			pages[k], _ = strconv.ParseUint(strings.Trim(v, " ."), 10, 64)
		}
	}
	m.Free = (pages["Pages free"] + pages["Pages speculative"]) * page
	m.Available = m.Free + pages["Pages inactive"]*page
	m.Cached = pages["File-backed pages"] * page
	if len(swap) > 0 {
		for _, s := range swapField.FindAllStringSubmatch(swap[0], -1) {
			v, _ := strconv.ParseFloat(s[2], 64)
			b := uint64(v * math.Pow(1024, float64(strings.Index("KMGT", s[3])+1)))
			if s[1] == "total" {
				m.SwapTotal = b
			} else {
				m.SwapFree = b
			}
		}
	}
	return m
}

// hiddenOnMac reports the mounts macOS keeps for itself: helper volumes
// that share the startup disk's space, so listing them would count it
// several times.
func hiddenOnMac(mount string) bool {
	return strings.HasPrefix(mount, "/System/Volumes/") || strings.HasPrefix(mount, "/private/var/") ||
		strings.HasPrefix(mount, "/Library/Developer/CoreSimulator/") || mount == "/dev"
}

var macMount = regexp.MustCompile(`^(.+?) on (.+) \(([^,)]+)`)

// macDisks reads "df -Pk", and the file system types from mount's
// "/dev/disk3s1s1 on / (apfs, sealed, local)". APFS volumes share their
// container's space, so what's used is what isn't free rather than the
// volume's own files.
func macDisks(df, mount []string) []DiskUsage {
	types := map[string]string{}
	for _, line := range mount {
		if m := macMount.FindStringSubmatch(line); m != nil {
			types[m[2]] = m[3]
		}
	}
	var out []DiskUsage
	for _, line := range df {
		f := strings.Fields(line)
		if len(f) < 6 || !strings.HasPrefix(f[0], "/dev/") {
			continue
		}
		total, err1 := strconv.ParseUint(f[1], 10, 64)
		used, err2 := strconv.ParseUint(f[2], 10, 64)
		free, err3 := strconv.ParseUint(f[3], 10, 64)
		dir := strings.Join(f[5:], " ")
		if err1 != nil || err2 != nil || err3 != nil || total == 0 || hiddenOnMac(dir) {
			continue
		}
		if types[dir] == "apfs" && free <= total {
			used = total - free
		}
		out = append(out, DiskUsage{Device: f[0], FSType: types[dir], Mount: dir, Total: total * 1024, Used: used * 1024, Free: free * 1024})
	}
	return out
}

var (
	ioRead  = regexp.MustCompile(`"Bytes \(Read\)"=(\d+)`)
	ioWrite = regexp.MustCompile(`"Bytes \(Write\)"=(\d+)`)
)

// macDiskIO reads the statistics of ioreg's storage drivers, one line
// per disk. They have no names there; their order is stable.
func macDiskIO(lines []string) []DiskCounter {
	var out []DiskCounter
	for i, line := range lines {
		rd, wr := ioRead.FindStringSubmatch(line), ioWrite.FindStringSubmatch(line)
		if rd == nil || wr == nil {
			continue
		}
		c := DiskCounter{Device: fmt.Sprintf("disk %d", i)}
		c.ReadBytes, _ = strconv.ParseUint(rd[1], 10, 64)
		c.WriteBytes, _ = strconv.ParseUint(wr[1], 10, 64)
		out = append(out, c)
	}
	return out
}

// macNet reads "netstat -ibn": of the lines per interface, the one of
// its link has the totals. Its address column can be empty, so the
// counters are found from the end: Ipkts Ierrs Ibytes Opkts Oerrs
// Obytes Coll.
func macNet(lines []string) []NetCounter {
	var out []NetCounter
	for _, line := range lines {
		f := strings.Fields(line)
		if len(f) < 10 || !strings.HasPrefix(f[2], "<Link#") {
			continue
		}
		name := strings.TrimSuffix(f[0], "*") // * marks one that's down
		rx, err1 := strconv.ParseUint(f[len(f)-5], 10, 64)
		tx, err2 := strconv.ParseUint(f[len(f)-2], 10, 64)
		if err1 != nil || err2 != nil || name == "lo0" || rx+tx == 0 {
			continue
		}
		out = append(out, NetCounter{Interface: name, RxBytes: rx, TxBytes: tx})
	}
	return out
}
