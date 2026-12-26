package ops

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/xmhrnx/serverus/internal/transport"
)

// answers replies to the commands starting with its keys; "" is the
// rest.
type answers map[string]transport.Output

func (a answers) Run(_ context.Context, command string) (transport.Output, error) {
	for prefix, out := range a {
		if prefix != "" && strings.HasPrefix(command, prefix) {
			return out, nil
		}
	}
	return a[""], nil
}

func says(stdout string) answers { return answers{"": {Stdout: []byte(stdout)}} }

func TestWindowsServices(t *testing.T) {
	list, err := Services{OS: "windows", Exec: says("\ufeff" + `[{"n":"W32Time","d":"Windows Time","s":"Running","m":"Auto","x":0},{"n":"Bad","d":"Bad","s":"Stopped","m":"Manual","x":1067},{"n":"Never","d":"","s":"Stopped","m":"Disabled","x":1077}]` + "\r\n")}.List(t.Context())
	if err != nil || len(list) != 3 {
		t.Fatalf("list = %+v, err = %v", list, err)
	}
	if !list[0].Running() || list[0].Enabled != "enabled" || list[0].Description != "Windows Time" {
		t.Errorf("running = %+v", list[0])
	}
	if !list[1].Failed() || list[1].Enabled != "manual" {
		t.Errorf("failed = %+v", list[1])
	}
	if list[2].Failed() || list[2].Running() || list[2].Enabled != "disabled" {
		t.Errorf("never started = %+v", list[2])
	}
}

func TestWindowsErrors(t *testing.T) {
	denied := answers{"": {ExitCode: 1, Stderr: []byte("Service 'x' cannot be stopped: Access is denied\r\n")}}
	if err := (Services{Exec: denied, OS: "windows"}).Do(t.Context(), "x", ServiceStop); !errors.Is(err, ErrNeedsAdmin) {
		t.Errorf("err = %v, want ErrNeedsAdmin", err)
	}
	if err := (Services{Exec: says(""), OS: "windows"}).Do(t.Context(), "x", ServiceReload); err == nil {
		t.Error("reloading a Windows service did nothing and reported success")
	}
	gone := answers{"": {ExitCode: 1, Stderr: []byte("no such process\r\n")}}
	if err := (RemoteProcesses{Exec: gone, OS: "windows"}).Signal(t.Context(), 5, SignalKill); !errors.Is(err, ErrProcessGone) {
		t.Errorf("err = %v, want ErrProcessGone", err)
	}
}

func TestWindowsProcesses(t *testing.T) {
	list, err := RemoteProcesses{OS: "windows", Exec: says(`[{"i":4,"p":0,"n":"System","c":null,"u":null,"l":null,"r":1000,"m":0.1,"e":0},{"i":100,"p":4,"n":"sql.exe","c":"sql.exe -s","u":"NT\\sql","l":55,"r":2048,"m":6,"e":180}]`)}.List(t.Context())
	if err != nil || len(list) != 2 || list[0].PID != 100 || list[0].Elapsed.Minutes() != 3 || list[1].Command != "System" {
		t.Errorf("list = %+v, err = %v", list, err)
	}
}

func TestWindowsAccounts(t *testing.T) {
	info, err := Accounts{OS: "windows", Exec: says(`{"g":"Administratoren","u":[{"n":"Administrator","s":"S-1-5-21-1-2-3-500","e":true,"a":true,"h":"C:\\Users\\Administrator","l":"2026-01-01 10:00"},{"n":"Gast","s":"S-1-5-21-1-2-3-501","e":false,"a":false,"h":null,"l":""}],"q":[" USERNAME              SESSIONNAME        ID  STATE   IDLE TIME  LOGON TIME",">administrator         rdp-tcp#0           2  Active          .  1/1/2026 10:00 AM"," bob                                        3  Disc            5  1/1/2026 9:00 AM"]}`)}.List(t.Context())
	if err != nil || len(info.Accounts) != 2 || info.AdminGroup != "Administratoren" {
		t.Fatalf("info = %+v, err = %v", info, err)
	}
	if a := info.Accounts[0]; !a.Admin || !a.Person() || a.UID != 500 {
		t.Errorf("administrator = %+v", a)
	}
	if a := info.Accounts[1]; !a.Locked || a.Person() {
		t.Errorf("guest = %+v", a)
	}
	if len(info.Online) != 2 || info.Online[0].Terminal != "session 2" || info.Online[1] != (Login{User: "bob", Terminal: "session 3", Since: "1/1/2026 9:00 AM"}) {
		t.Errorf("online = %+v", info.Online)
	}
}

func TestPasswordLineBreaks(t *testing.T) {
	for _, os := range []string{"", "darwin", "windows"} {
		a := Accounts{Exec: says(""), OS: os}
		if a.SetPassword(t.Context(), "ann", "x\nroot:pwned") == nil || a.Add(t.Context(), "ann", "x\r", false, "") == nil {
			t.Errorf("%q: a password with a line break was accepted", os)
		}
	}
}

func TestWindowsDrives(t *testing.T) {
	drives, err := Drives{OS: "windows", Exec: says(`[{"n":0,"m":"Samsung","s":500,"b":"NVMe","v":[{"p":"\\\\?\\Volume{aa}\\","s":400,"f":"NTFS","t":"","a":100,"o":true,"d":["C:\\"]}]},{"n":1,"m":"USB Stick","s":80,"b":"USB","v":[{"p":"\\\\?\\Volume{bb}\\","s":80,"f":"exFAT","t":"STICK","a":10,"o":false,"d":[]}]}]`)}.List(t.Context())
	if err != nil || len(drives) != 2 {
		t.Fatalf("drives = %+v, err = %v", drives, err)
	}
	if d := drives[0]; d.Transport != "usb" || !d.External() || d.Volumes[0].Mounted() || !d.Volumes[0].Mountable() {
		t.Errorf("stick = %+v", d)
	}
	if d := drives[1]; !d.System() || d.Volumes[0].MountPoint != `C:\` || d.Volumes[0].Used != 300 {
		t.Errorf("system disk = %+v", d)
	}
}

func TestWindowsFirewall(t *testing.T) {
	st, err := Firewall{OS: "windows", Exec: says(`{"on":true,"in":"NotConfigured","rules":[{"i":"r1","n":"Web","a":"Allow","p":"TCP","l":"80,443","r":"Any"},{"i":"r2","n":"Nope","a":"Block","p":"Any","l":"Any","r":"10.0.0.0/8"}]}`)}.Status(t.Context())
	if err != nil || !st.Active || len(st.Rules) != 2 {
		t.Fatalf("status = %+v, err = %v", st, err)
	}
	if st.Rules[0] != (FirewallRule{ID: "r1", To: "80,443/tcp  ·  Web", Action: "ALLOW", From: "Anywhere"}) || st.Rules[1].Action != "DENY" {
		t.Errorf("rules = %+v", st.Rules)
	}
	if err := (Firewall{Exec: says(""), OS: "windows"}).Allow(t.Context(), "https", "", false); err == nil {
		t.Error("a service name was accepted as a port")
	}
}

func TestLearnMAC(t *testing.T) {
	for os, out := range map[string]string{"linux": "aa:bb:cc:dd:ee:ff\n", "darwin": "aa:bb:cc:dd:ee:ff\n", "windows": "AA-BB-CC-DD-EE-FF\r\n"} {
		if mac := LearnMAC(t.Context(), says(out), os); mac != "aa:bb:cc:dd:ee:ff" {
			t.Errorf("%s: %q", os, mac)
		}
	}
}

// cmd.exe, the usual shell of a Windows SSH server, takes no more than
// 8191 characters.
func TestWindowsScriptsFitCmd(t *testing.T) {
	long := strings.Repeat("x", 200)
	for name, script := range map[string]string{
		"services": windowsServices, "service logs": windowsServiceLogs + long, "service status": windowsServiceStatus + long,
		"processes": windowsProcesses, "users": windowsListUsers, "firewall": windowsFirewallStatus, "drives": windowsDrives,
		"tasks": windowsTasks, "logs": windowsLogScript(LogQuery{Priority: 4, Since: "today", Unit: long, Grep: long, Lines: 500}),
	} {
		if n := len(transport.PowerShell(script)); n > 8000 {
			t.Errorf("%s: the command line is %d characters", name, n)
		}
	}
}
