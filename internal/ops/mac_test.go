package ops

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestParseLaunchd(t *testing.T) {
	list := parseLaunchd(`@@system
com.apple.xpc.launchd.domain.system = {
	type = system
	services = {
		     345      - 	com.apple.syslogd
		       0     -9 	com.apple.idle
		       0     78 	org.nginx
		       0      - 	com.example.off
	}

	unmanaged processes = {
	}

	disabled services = {
		"com.example.off" => disabled
		"com.example.gone" => true
		"com.apple.syslogd" => enabled
	}
}
@@gui/501
	services = {
		     900      0 	com.docker.helper
	}
`)
	got := map[string]string{}
	var order []string
	for _, s := range list {
		got[s.Unit] = s.Active + " " + s.Sub + " " + s.Enabled
		order = append(order, s.Unit)
	}
	want := map[string]string{
		"system/com.apple.syslogd":  "active running enabled",
		"system/com.apple.idle":     "inactive waiting enabled",
		"system/org.nginx":          "failed exit 78 enabled",
		"system/com.example.off":    "inactive waiting disabled",
		"system/com.example.gone":   "inactive not loaded disabled",
		"gui/501/com.docker.helper": "active running enabled",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if !strings.Contains(order[len(order)-1], "com.apple.") || strings.Contains(order[0], "com.apple.") {
		t.Errorf("Apple's services aren't last: %v", order)
	}
}

func TestParseMacPS(t *testing.T) {
	procs := parseMacPS(`  501     1 ann       12.5  1.2 204800 02-03:04:05 S    ??       /Applications/My App.app/Contents/MacOS/My App
  777   501 root       0.0  0.1   1024       01:02 Ss+  ttys000  -zsh
@@args
  501 /Applications/My App.app/Contents/MacOS/My App --flag a b
  777 -zsh
`)
	want := []Process{
		{PID: 501, PPID: 1, User: "ann", CPU: 12.5, Memory: 1.2, RSS: 200 << 20, Elapsed: 51*time.Hour + 4*time.Minute + 5*time.Second, State: "S", Name: "My App", Command: "/Applications/My App.app/Contents/MacOS/My App --flag a b"},
		{PID: 777, PPID: 501, User: "root", Memory: 0.1, RSS: 1 << 20, Elapsed: 62 * time.Second, State: "Ss+", TTY: "ttys000", Name: "-zsh", Command: "-zsh"},
	}
	if !reflect.DeepEqual(procs, want) {
		t.Errorf("got %+v\nwant %+v", procs, want)
	}
}

func TestParseMacAccounts(t *testing.T) {
	info := parseMacAccounts(`name: root
password: *
uid: 0
gid: 0
dir: /var/root
shell: /bin/sh

name: ann
uid: 501
dir: /Users/ann
shell: /bin/zsh

name: _www
uid: 70
dir: /Library/WebServer
shell: /usr/bin/false

name: nobody
uid: -2
dir: /var/empty

@@group
name: admin
gid: 80
users: root ann

@@locked
ann
@@who
ann      ttys000      Dec  3 10:11 (10.0.0.2)
@@last
ann  ttys000  10.0.0.2  Tue Dec  3 10:11   still logged in
`)
	people := []string{}
	for _, a := range info.Accounts {
		if a.Person() {
			people = append(people, a.Name)
		}
	}
	if !reflect.DeepEqual(people, []string{"root", "ann"}) {
		t.Errorf("people = %v", people)
	}
	if a := info.Accounts[1]; !a.Admin || !a.Locked || a.Home != "/Users/ann" {
		t.Errorf("ann = %+v", a)
	}
	if len(info.Online) != 1 || info.Online[0].From != "10.0.0.2" || len(info.Recent) != 1 {
		t.Errorf("online = %+v, recent = %v", info.Online, info.Recent)
	}
}

func TestParseALF(t *testing.T) {
	st := parseALF(`Firewall is enabled. (State = 1)
Firewall has block all state set to disabled.
Total number of apps = 2
1 : /Applications/My App.app
             (Allow incoming connections)

2 : /usr/bin/python3
             (Block incoming connections)
`)
	want := []FirewallRule{
		{ID: "app:/Applications/My App.app", To: "/Applications/My App.app", Action: "ALLOW", From: "Anywhere"},
		{ID: "app:/usr/bin/python3", To: "/usr/bin/python3", Action: "DENY", From: "Anywhere"},
	}
	if !st.Active || !reflect.DeepEqual(st.Rules, want) {
		t.Errorf("got %+v", st)
	}
	if parseALF("Firewall is disabled. (State = 0)\n").Active {
		t.Error("a disabled firewall is reported on")
	}
}

func TestParseMacUpdates(t *testing.T) {
	p := parseMacUpdates(`@@brew
wget (1.21.3) < 1.24.5
python@3.12 (3.12.1, 3.12.2) < 3.12.4
@@apple
Software Update Tool

Software Update found the following new or updated software:
* Label: macOS Sonoma 14.5-23F79
	Title: macOS Sonoma 14.5, Version: 14.5, Size: 123K, Recommended: YES, Action: restart,
`)
	want := []Update{
		{Name: "wget", From: "1.21.3", To: "1.24.5"},
		{Name: "python@3.12", From: "3.12.1, 3.12.2", To: "3.12.4"},
		{Name: "macOS Sonoma 14.5-23F79", To: "14.5"},
	}
	if !reflect.DeepEqual(p.Updates, want) {
		t.Errorf("got %+v", p.Updates)
	}
	for _, u := range want {
		if brewName.MatchString(u.Name) != (u.From != "") {
			t.Errorf("%s goes to the wrong installer", u.Name)
		}
	}
}

func TestMacLog(t *testing.T) {
	args := macLogArgs(LogQuery{Priority: 3, Since: "24 hours ago", Unit: "sshd", Grep: `it's "x"`})
	want := `log show --style ndjson --last 1440m --predicate '(messageType == error OR messageType == fault) AND (process == "sshd" OR subsystem == "sshd") AND eventMessage CONTAINS[c] "it'\''s \"x\""'`
	if args != want {
		t.Errorf("got  %s\nwant %s", args, want)
	}
	entries := parseMacLog(`{"timestamp":"2024-05-30 10:11:12.345678-0700","messageType":"Error","eventMessage":"no","processImagePath":"\/usr\/sbin\/sshd","subsystem":"com.openssh"}
{"count":1,"finished":1}
`)
	if len(entries) != 1 || entries[0].Priority != 3 || entries[0].Source != "sshd" || entries[0].Time.UTC().Hour() != 17 {
		t.Errorf("entries = %+v", entries)
	}
}

func TestParseDiskutil(t *testing.T) {
	drives, err := parseDiskutil(`{"AllDisksAndPartitions":[
{"DeviceIdentifier":"disk0","Size":500277792768,"Content":"GUID_partition_scheme","Partitions":[{"DeviceIdentifier":"disk0s1","Size":524288000,"Content":"Apple_APFS_ISC"},{"DeviceIdentifier":"disk0s2","Size":494384795648,"Content":"Apple_APFS"}]},
{"DeviceIdentifier":"disk3","Size":494384795648,"Content":"EF57347C","APFSPhysicalStores":[{"DeviceIdentifier":"disk0s2"}],"APFSVolumes":[
 {"DeviceIdentifier":"disk3s1","VolumeName":"Macintosh HD","Size":494384795648,"CapacityInUse":10000,"MountedSnapshots":[{"SnapshotMountPoint":"/"}]},
 {"DeviceIdentifier":"disk3s2","VolumeName":"Preboot","MountPoint":"/System/Volumes/Preboot","Size":494384795648},
 {"DeviceIdentifier":"disk3s3","VolumeName":"Recovery","Size":494384795648},
 {"DeviceIdentifier":"disk3s5","VolumeName":"Data","MountPoint":"/System/Volumes/Data","Size":494384795648,"CapacityInUse":260000}]},
{"DeviceIdentifier":"disk4","Size":1000,"Content":"GUID_partition_scheme","Partitions":[]},
{"DeviceIdentifier":"disk5","Size":16000000000,"Content":"FDisk_partition_scheme","Partitions":[{"DeviceIdentifier":"disk5s1","Size":15990000000,"Content":"DOS_FAT_32","VolumeName":"MY STICK","MountPoint":"/Volumes/MY STICK"}]}]}
@@df
Filesystem 1024-blocks Used Available Capacity Mounted on
/dev/disk3s1s1 482797652 100 200 5% /
/dev/disk5s1 15000000 5000000 1000 34% /Volumes/MY STICK

@@disk0
{"MediaName":"APPLE SSD","BusProtocol":"Apple Fabric","Internal":true,"RemovableMedia":false}

@@disk4
{"MediaName":"Disk Image","BusProtocol":"Disk Image","Internal":false}

@@disk5
{"MediaName":"Ultra Fit","BusProtocol":"USB","Internal":false,"RemovableMedia":true}
`)
	if err != nil {
		t.Fatal(err)
	}
	if len(drives) != 2 {
		t.Fatalf("got %+v, want the stick and the built-in disk", drives)
	}
	stick, internal := drives[0], drives[1]
	if stick.Model != "Ultra Fit" || !stick.External() || stick.System() || len(stick.Volumes) != 1 || stick.Volumes[0].Avail != 1000*1024 || stick.Volumes[0].FSType != "vfat" {
		t.Errorf("stick = %+v", stick)
	}
	if internal.External() || !internal.System() || len(internal.Volumes) != 2 || internal.Volumes[0].MountPoint != "/" || !internal.Volumes[1].System() {
		t.Errorf("built-in = %+v", internal)
	}
}

func TestMacUnmountBusy(t *testing.T) {
	ex := answers{"diskutil unmount": {ExitCode: 1, Stdout: []byte("Volume STICK on disk5s1 failed to unmount: dissented by PID 812 (/usr/bin/vim)\nDissenter parent PPID 700 (/bin/zsh)\n")}}
	err := Drives{Exec: ex, OS: "darwin"}.Unmount(t.Context(), Volume{Name: "disk5s1", Path: "/dev/disk5s1", MountPoint: "/Volumes/STICK"})
	var busy *BusyError
	if !errors.As(err, &busy) || len(busy.Users) != 1 || busy.Users[0].PID != 812 || busy.Users[0].Name != "vim" {
		t.Errorf("err = %#v", err)
	}
}
