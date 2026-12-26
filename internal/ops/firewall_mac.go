package ops

import (
	"context"
	"errors"
	"regexp"
	"strings"
)

// alf is macOS's application firewall, which allows or blocks apps
// rather than ports.
const alf = "/usr/libexec/ApplicationFirewall/socketfilterfw"

func (f Firewall) statusMac(ctx context.Context) (FirewallStatus, error) {
	out, err := run(ctx, f.Exec, alf+" --getglobalstate; "+alf+" --getblockall; "+alf+" --listapps")
	if err != nil {
		return FirewallStatus{}, err
	}
	return parseALF(out), nil
}

var alfApp = regexp.MustCompile(`^\d+\s*:\s+(\S.*)$`)

// parseALF reads the state, then the apps, each on a "1 : /path" line
// followed by what happens to its connections.
func parseALF(out string) FirewallStatus {
	st := FirewallStatus{Tool: "macOS firewall", Default: "ask for new apps"}
	app := ""
	for line := range strings.SplitSeq(out, "\n") {
		line = strings.TrimSpace(line)
		low := strings.ToLower(line)
		m := alfApp.FindStringSubmatch(line)
		switch {
		case strings.HasPrefix(low, "firewall is "):
			st.Active = strings.HasPrefix(low, "firewall is enabled")
			if strings.Contains(low, "blocking all") {
				st.Default = "block everything"
			}
		case m != nil:
			app = m[1]
		case app != "" && strings.Contains(low, "incoming connections"):
			action := "ALLOW"
			if strings.Contains(low, "block") {
				action = "DENY"
			}
			st.Rules = append(st.Rules, FirewallRule{ID: "app:" + app, To: app, Action: action, From: "Anywhere"})
			app = ""
		}
	}
	return st
}

func (f Firewall) allowMac(ctx context.Context, app, from string, deny bool) error {
	if !strings.HasPrefix(app, "/") {
		return errors.New("the macOS firewall allows apps, not ports: enter the path of an app or program, like /Applications/Safari.app")
	}
	if from != "" {
		return errors.New("the macOS firewall can't tell addresses apart; leave From empty")
	}
	verb := "--unblockapp"
	if deny {
		verb = "--blockapp"
	}
	_, err := runAsRoot(ctx, f.Exec, alf+" --add "+Quote(app)+" && "+alf+" "+verb+" "+Quote(app))
	return err
}

func (f Firewall) setActiveMac(ctx context.Context, on bool) error {
	state := "off"
	if on {
		state = "on"
	}
	_, err := runAsRoot(ctx, f.Exec, alf+" --setglobalstate "+state)
	return err
}
