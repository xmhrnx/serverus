package ops

import (
	"regexp"
	"strings"
)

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
