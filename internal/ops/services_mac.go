package ops

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// macServices prints launchd's system services, then the signed-in
// user's: of their desktop session, or of their background one when
// nobody is at the screen.
const macServices = `u=$(id -u); d=gui/$u; launchctl print $d >/dev/null 2>&1 || d=user/$u
for x in system $d; do echo "@@$x"; launchctl print $x 2>/dev/null; done; exit 0`

func (s Services) listMac(ctx context.Context) ([]Service, error) {
	out, err := run(ctx, s.Exec, "sh -c "+Quote(macServices))
	if err != nil {
		return nil, err
	}
	return parseLaunchd(out), nil
}

// parseLaunchd reads "launchctl print" of several domains, each after a
// "@@domain" line. A service's Unit is its target, "system/com.example",
// which every launchctl command takes. Apple's own come last.
func parseLaunchd(out string) []Service {
	var list []Service
	domain, block := "", ""
	first := 0 // of the domain in list
	index := map[string]int{}
	for line := range strings.SplitSeq(out, "\n") {
		if d, ok := strings.CutPrefix(line, "@@"); ok {
			domain, block, first = strings.TrimSpace(d), "", len(list)
			clear(index)
			continue
		}
		t := strings.TrimSpace(line)
		if name, ok := strings.CutSuffix(t, " = {"); ok {
			block = name
			continue
		}
		if t == "}" {
			block = ""
			continue
		}
		switch block {
		case "services":
			f := strings.Fields(t)
			if len(f) < 3 {
				continue
			}
			pid, err := strconv.Atoi(f[0])
			if err != nil {
				continue
			}
			label := strings.Join(f[2:], " ")
			svc := Service{Unit: domain + "/" + label, Load: "loaded", Active: "inactive", Sub: "waiting", Enabled: "enabled"}
			// A negative status is the signal that ended it, usually
			// launchd's own when the service was idle.
			if code, err := strconv.Atoi(f[1]); pid > 0 {
				svc.Active, svc.Sub = "active", "running"
				svc.Description = fmt.Sprintf("Process %d", pid)
			} else if err == nil && code > 0 {
				svc.Active, svc.Sub = "failed", fmt.Sprintf("exit %d", code)
				svc.Description = fmt.Sprintf("Exited with status %d", code)
			}
			index[label] = len(list)
			list = append(list, svc)
		case "disabled services":
			// "com.example" => disabled, or => true before macOS 13.
			label, state, ok := strings.Cut(t, " => ")
			label = strings.Trim(label, `"`)
			if !ok || (state != "disabled" && state != "true") {
				continue
			}
			if i, ok := index[label]; ok && i >= first {
				list[i].Enabled = "disabled"
			} else {
				list = append(list, Service{Unit: domain + "/" + label, Load: "not-loaded", Active: "inactive", Sub: "not loaded", Enabled: "disabled"})
			}
		}
	}
	apple := func(s Service) bool { return strings.Contains(s.Unit, "/com.apple.") }
	slices.SortStableFunc(list, func(a, b Service) int {
		switch {
		case !apple(a) && apple(b):
			return -1
		case apple(a) && !apple(b):
			return 1
		}
		return strings.Compare(a.Unit, b.Unit)
	})
	return list
}

func macServiceCommand(unit string, action ServiceAction) string {
	target := Quote(unit)
	switch action {
	case ServiceStart:
		return "launchctl kickstart " + target
	case ServiceStop:
		return "launchctl kill SIGTERM " + target
	case ServiceRestart:
		return "launchctl kickstart -k " + target
	case ServiceReload:
		return "launchctl kill SIGHUP " + target
	}
	return fmt.Sprintf("launchctl %s %s", action, target) // enable, disable
}

// macServiceLogs is the last hour of the messages the service's program
// wrote. log show has no way to stop at the newest lines, so a longer
// period would take minutes.
func macServiceLogs(unit string, lines int) string {
	return `p=$(launchctl print ` + Quote(unit) + ` 2>/dev/null | sed -n 's/^[[:space:]]*program = //p' | head -n 1)
[ -n "$p" ] || p=` + Quote(unit[strings.LastIndexAny(unit, "/.")+1:]) + `
log show --last 1h --style compact --predicate "process == \"${p##*/}\"" | tail -n ` + strconv.Itoa(lines)
}
