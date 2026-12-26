package monitor

import (
	"errors"
	"math"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/xmhrnx/serverus/internal/transport"
)

func TestParseMacProbe(t *testing.T) {
	data, err := os.ReadFile("testdata/probe_mac.txt")
	if err != nil {
		t.Fatal(err)
	}
	r, err := parseMacProbe(string(data), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	want := SystemInfo{Hostname: "mini.local", OS: "macOS 14.5", Kernel: "Darwin 23.5.0 arm64", CPUModel: "Apple M2", Cores: 8, Uptime: 90000 * time.Second}
	if r.System != want {
		t.Errorf("system = %+v, want %+v", r.System, want)
	}
	if r.Load != [3]float64{2.31, 1.98, 1.75} || r.Processes != 512 {
		t.Errorf("load = %v, processes = %d", r.Load, r.Processes)
	}
	// top's first sample is since the Mac started.
	if r.Usage == nil || r.Usage.Busy != 25 {
		t.Errorf("usage = %+v, want 25%% busy", r.Usage)
	}
	mem := Memory{Total: 16 << 30, Free: 15000 * 16384, Available: 215000 * 16384, Cached: 120000 * 16384, SwapTotal: 2 << 30, SwapFree: 1536 << 20}
	if r.Memory != mem {
		t.Errorf("memory = %+v, want %+v", r.Memory, mem)
	}
	disks := []DiskUsage{
		{Device: "/dev/disk3s1s1", FSType: "apfs", Mount: "/", Total: 482797652 * 1024, Used: 282797652 * 1024, Free: 200000000 * 1024},
		{Device: "/dev/disk5s1", FSType: "exfat", Mount: "/Volumes/USB STICK", Total: 15000000 * 1024, Used: 5000000 * 1024, Free: 10000000 * 1024},
	}
	if !reflect.DeepEqual(r.Disks, disks) {
		t.Errorf("disks = %+v, want %+v", r.Disks, disks)
	}
	if len(r.DiskIO) != 1 || r.DiskIO[0].ReadBytes != 5e9 || r.DiskIO[0].WriteBytes != 3e9 {
		t.Errorf("disk I/O = %+v", r.DiskIO)
	}
	net := []NetCounter{{Interface: "en0", RxBytes: 70000000, TxBytes: 9000000}, {Interface: "utun0", RxBytes: 300, TxBytes: 400}}
	if !reflect.DeepEqual(r.Net, net) {
		t.Errorf("net = %+v, want %+v", r.Net, net)
	}
	if s := derive(r, nil); s.CPUPercent != 25 {
		t.Errorf("CPU = %v from the first reading, want 25", s.CPUPercent)
	}
	if _, err := parseMacProbe("@@host\nx\n@@end\n", time.Now()); !errors.Is(err, ErrUnsupportedOS) {
		t.Errorf("err = %v, want ErrUnsupportedOS", err)
	}
}

func TestParseWindowsProbe(t *testing.T) {
	data, err := os.ReadFile("testdata/probe_windows.json")
	if err != nil {
		t.Fatal(err)
	}
	r, err := parseWindowsProbe("\ufeff"+string(data)+"\r\n", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	want := SystemInfo{Hostname: "WINSRV", OS: "Windows Server 2022 Standard", Kernel: "Windows 10.0.20348 64-bit", CPUModel: "Intel(R) Xeon(R) Gold", Cores: 2, Uptime: 50 * time.Hour, NoLoad: true}
	if r.System != want {
		t.Errorf("system = %+v, want %+v", r.System, want)
	}
	if want := (CPUTimes{User: 3000, System: 940, Idle: 170000, IRQ: 20, SoftIRQ: 40}); r.CPU != want {
		t.Errorf("CPU = %+v, want %+v", r.CPU, want)
	}
	if r.Memory.Total != 16776704*1024 || r.Memory.Used() != 8388352*1024 || r.Memory.SwapUsed() != 100<<20 {
		t.Errorf("memory = %+v", r.Memory)
	}
	if len(r.Net) != 1 || len(r.DiskIO) != 1 || r.Processes != 142 {
		t.Errorf("net = %+v, disk I/O = %+v, processes = %d", r.Net, r.DiskIO, r.Processes)
	}
	if len(r.Sensors) != 1 || math.Abs(r.Sensors[0].Celsius-40.05) > 0.01 || math.Abs(r.Sensors[0].Critical-100.05) > 0.01 {
		t.Errorf("sensors = %+v", r.Sensors)
	}
	r.Disks = append(r.Disks, DiskUsage{Mount: `D:\`, Total: 1 << 50})
	if d, ok := derive(r, nil).RootDisk(); !ok || d.Mount != `C:\` || d.Used != 60<<30 {
		t.Errorf("system disk = %+v", d)
	}
	for _, out := range []string{"not JSON", "{}"} {
		if _, err := parseWindowsProbe(out, time.Now()); !errors.Is(err, ErrUnsupportedOS) {
			t.Errorf("%q: err = %v, want ErrUnsupportedOS", out, err)
		}
	}
}

// cmd.exe, the usual shell of a Windows SSH server, takes no more than
// 8191 characters.
func TestWindowsProbeFitsCmd(t *testing.T) {
	if n := len(transport.PowerShell(windowsProbe)); n > 8000 {
		t.Errorf("the probe's command line is %d characters", n)
	}
}
