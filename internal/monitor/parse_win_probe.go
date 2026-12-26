package monitor

import (
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type windowsReading struct {
	Host     string      `json:"host"`
	OS       string      `json:"os"`
	Version  string      `json:"ver"`
	Arch     string      `json:"arch"`
	Uptime   int64       `json:"up"` // seconds
	CPU      string      `json:"cpu"`
	Memory   uint64      `json:"mem"` // kB, like Free
	Free     uint64      `json:"free"`
	Procs    int         `json:"procs"`
	Swap     uint64      `json:"swap"` // MB, like SwapUsed
	SwapUsed uint64      `json:"swapused"`
	Cores    [][]float64 `json:"cores"` // user, privileged, idle, interrupt, DPC
	Disks    []struct {
		Device string `json:"d"`
		FSType string `json:"f"`
		Size   uint64 `json:"s"`
		Free   uint64 `json:"a"`
	} `json:"disks"`
	IO []struct {
		Name  string `json:"n"`
		Read  uint64 `json:"r"`
		Write uint64 `json:"w"`
	} `json:"io"`
	Net []struct {
		Name string `json:"n"`
		Rx   uint64 `json:"r"`
		Tx   uint64 `json:"t"`
	} `json:"net"`
	Temps []struct {
		Name     string  `json:"n"`
		Kelvin   float64 `json:"t"` // tenths, like Critical
		Critical float64 `json:"c"`
	} `json:"temps"`
}

// parseWindowsProbe turns windowsProbe's output into a Reading.
func parseWindowsProbe(out string, now time.Time) (Reading, error) {
	out = strings.TrimSpace(strings.TrimPrefix(out, "\ufeff"))
	if out == "" {
		return Reading{}, errors.New("the server returned no data")
	}
	var w windowsReading
	if err := json.Unmarshal([]byte(out), &w); err != nil || w.Memory == 0 {
		return Reading{}, ErrUnsupportedOS
	}
	r := Reading{Time: now, Processes: w.Procs}
	r.System = SystemInfo{
		Hostname: w.Host, OS: strings.TrimSpace(strings.TrimPrefix(w.OS, "Microsoft ")),
		Kernel:   strings.TrimSpace("Windows " + w.Version + " " + w.Arch),
		CPUModel: strings.Join(strings.Fields(w.CPU), " "),
		Uptime:   time.Duration(w.Uptime) * time.Second, NoLoad: true,
	}
	for _, c := range w.Cores {
		if len(c) < 5 {
			continue
		}
		// Privileged time includes handling interrupts and DPCs.
		t := CPUTimes{User: c[0], System: max(0, c[1]-c[3]-c[4]), Idle: c[2], IRQ: c[3], SoftIRQ: c[4]}
		r.Cores = append(r.Cores, t)
		r.CPU.User += t.User
		r.CPU.System += t.System
		r.CPU.Idle += t.Idle
		r.CPU.IRQ += t.IRQ
		r.CPU.SoftIRQ += t.SoftIRQ
	}
	r.System.Cores = len(r.Cores)
	r.Memory = Memory{Total: w.Memory * 1024, Available: w.Free * 1024, Free: w.Free * 1024, SwapTotal: w.Swap << 20}
	if w.SwapUsed < w.Swap {
		r.Memory.SwapFree = (w.Swap - w.SwapUsed) << 20
	}
	for _, d := range w.Disks {
		if d.Free <= d.Size {
			r.Disks = append(r.Disks, DiskUsage{Device: d.Device, FSType: d.FSType, Mount: d.Device + `\`, Total: d.Size, Used: d.Size - d.Free, Free: d.Free})
		}
	}
	for _, d := range w.IO {
		r.DiskIO = append(r.DiskIO, DiskCounter{Device: d.Name, ReadBytes: d.Read, WriteBytes: d.Write})
	}
	for _, n := range w.Net {
		if n.Rx+n.Tx > 0 {
			r.Net = append(r.Net, NetCounter{Interface: n.Name, RxBytes: n.Rx, TxBytes: n.Tx})
		}
	}
	for _, t := range w.Temps {
		if c := t.Kelvin/10 - 273.15; c > 0 && c < 200 {
			s := Sensor{Name: t.Name, Celsius: c}
			if crit := t.Critical/10 - 273.15; crit > 0 {
				s.Critical = crit
			}
			r.Sensors = append(r.Sensors, s)
		}
	}
	return r, nil
}
