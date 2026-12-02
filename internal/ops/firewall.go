package ops

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/xmhrnx/serverus/internal/transport"
)

// FirewallRule is one rule of the firewall.
type FirewallRule struct {
	// ID removes the rule: ufw's rule number, or firewalld's "port:22/tcp"
	// or "service:ssh".
	ID     string
	To     string // "22/tcp", "ssh", "Anywhere"
	Action string // ALLOW, DENY, REJECT, LIMIT
	From   string
	V6     bool
}

// FirewallStatus is the firewall's state and rules.
type FirewallStatus struct {
	Tool    string // "ufw" or "firewalld"
	Active  bool
	Default string // the default incoming policy, when the tool says
	Rules   []FirewallRule
}

// Firewall manages ufw or firewalld.
type Firewall struct {
	Exec transport.Executor
}

// ErrNoFirewall is returned when neither ufw nor firewalld is installed.
var ErrNoFirewall = errors.New("neither ufw nor firewalld is installed on this server")

func (f Firewall) tool(ctx context.Context) (string, error) {
	out, err := run(ctx, f.Exec, "sh -c "+Quote(`command -v ufw >/dev/null && { echo ufw; exit 0; }; command -v firewall-cmd >/dev/null && { echo firewalld; exit 0; }; echo none`))
	if err != nil {
		return "", err
	}
	t := strings.TrimSpace(out)
	if t == "none" {
		return "", ErrNoFirewall
	}
	return t, nil
}

// Status reads the firewall, as root (both tools need it).
func (f Firewall) Status(ctx context.Context) (FirewallStatus, error) {
	t, err := f.tool(ctx)
	if err != nil {
		return FirewallStatus{}, err
	}
	if t == "ufw" {
		out, err := runAsRoot(ctx, f.Exec, "ufw status numbered verbose")
		if err != nil {
			return FirewallStatus{}, err
		}
		return parseUFW(out), nil
	}
	out, err := runAsRoot(ctx, f.Exec, "firewall-cmd --state 2>&1; echo @@; firewall-cmd --list-all")
	if err != nil && !strings.Contains(err.Error(), "not running") {
		return FirewallStatus{}, err
	}
	return parseFirewalld(out), nil
}

var ufwRule = regexp.MustCompile(`^\[\s*(\d+)\]\s+(.+?)\s+(ALLOW|DENY|REJECT|LIMIT)(?: IN| OUT| FWD)?\s+(.+)$`)

func parseUFW(out string) FirewallStatus {
	st := FirewallStatus{Tool: "ufw"}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "Status:"):
			st.Active = strings.Contains(line, "active") && !strings.Contains(line, "inactive")
		case strings.HasPrefix(line, "Default:"):
			st.Default = strings.TrimSpace(strings.TrimPrefix(line, "Default:"))
		default:
			if m := ufwRule.FindStringSubmatch(line); m != nil {
				r := FirewallRule{ID: m[1], To: strings.TrimSpace(strings.TrimSuffix(m[2], "(v6)")), Action: m[3], From: strings.TrimSpace(strings.TrimSuffix(m[4], "(v6)"))}
				r.V6 = strings.Contains(m[2], "(v6)")
				st.Rules = append(st.Rules, r)
			}
		}
	}
	return st
}

func parseFirewalld(out string) FirewallStatus {
	st := FirewallStatus{Tool: "firewalld"}
	state, rest, _ := strings.Cut(out, "@@")
	st.Active = strings.TrimSpace(state) == "running"
	for _, line := range strings.Split(rest, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok {
			continue
		}
		switch k {
		case "target":
			st.Default = strings.TrimSpace(v)
		case "services":
			for _, s := range strings.Fields(v) {
				st.Rules = append(st.Rules, FirewallRule{ID: "service:" + s, To: s, Action: "ALLOW", From: "Anywhere"})
			}
		case "ports":
			for _, p := range strings.Fields(v) {
				st.Rules = append(st.Rules, FirewallRule{ID: "port:" + p, To: p, Action: "ALLOW", From: "Anywhere"})
			}
		}
	}
	return st
}

var portSpec = regexp.MustCompile(`^\d{1,5}(:\d{1,5})?(/(tcp|udp))?$|^[a-z][a-z0-9-]*$`)

// Allow opens port ("22/tcp", "8000:8100/tcp" or a service like
// "https"), from anywhere or from one address.
func (f Firewall) Allow(ctx context.Context, port, from string, deny bool) error {
	if !portSpec.MatchString(port) {
		return errors.New(`enter a port like 443/tcp, a range like 8000:8100/tcp, or a service name like https`)
	}
	t, err := f.tool(ctx)
	if err != nil {
		return err
	}
	if t == "ufw" {
		verb := "allow"
		if deny {
			verb = "deny"
		}
		cmd := "ufw " + verb + " " + Quote(port)
		if from != "" {
			proto := ""
			p, pr, ok := strings.Cut(port, "/")
			if ok {
				proto = " proto " + Quote(pr)
			}
			cmd = fmt.Sprintf("ufw %s from %s to any port %s%s", verb, Quote(from), Quote(p), proto)
		}
		_, err = runAsRoot(ctx, f.Exec, cmd)
		return err
	}
	if deny || from != "" {
		return errors.New("with firewalld, Serverus opens ports for everyone; use rich rules in the terminal for the rest")
	}
	kind := "--add-port=" + Quote(strings.ReplaceAll(port, ":", "-"))
	if !strings.ContainsAny(port, "0123456789") {
		kind = "--add-service=" + Quote(port)
	}
	_, err = runAsRoot(ctx, f.Exec, "firewall-cmd --permanent "+kind+" && firewall-cmd --reload")
	return err
}

// Delete removes rule.
func (f Firewall) Delete(ctx context.Context, r FirewallRule) error {
	if kind, v, ok := strings.Cut(r.ID, ":"); ok && (kind == "port" || kind == "service") {
		_, err := runAsRoot(ctx, f.Exec, "firewall-cmd --permanent --remove-"+kind+"="+Quote(v)+" && firewall-cmd --reload")
		return err
	}
	_, err := runAsRoot(ctx, f.Exec, "ufw --force delete "+Quote(r.ID))
	return err
}

// SetActive turns the firewall on or off. Turning ufw on first allows
// SSH, so the connection Serverus uses isn't cut.
func (f Firewall) SetActive(ctx context.Context, on bool) error {
	t, err := f.tool(ctx)
	if err != nil {
		return err
	}
	var cmd string
	switch {
	case t == "ufw" && on:
		cmd = "ufw allow OpenSSH >/dev/null 2>&1 || ufw allow 22/tcp; ufw --force enable"
	case t == "ufw":
		cmd = "ufw disable"
	case on:
		cmd = "systemctl enable --now firewalld"
	default:
		cmd = "systemctl disable --now firewalld"
	}
	_, err = runAsRoot(ctx, f.Exec, cmd)
	return err
}
