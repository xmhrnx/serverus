package ops

import (
	"regexp"
	"strconv"
	"strings"
)

var whoLine = regexp.MustCompile(`^(\S+)\s+(\S+)\s+(\d{4}-\d\d-\d\d \d\d:\d\d|\w{3}\s+\d+\s+\d\d:\d\d)\s*(?:\((.*)\))?`)

func parseAccounts(out string) AccountsInfo {
	// The passwd lines come first, then sections introduced by "@@name".
	first, sections := cutSections(out)
	sections["passwd"] = first
	info := AccountsInfo{}
	members := map[string][]string{}
	present := map[string]bool{}
	for _, line := range strings.Split(sections["group"], "\n") {
		f := strings.Split(line, ":")
		if len(f) < 4 {
			continue
		}
		present[f[0]] = true
		for _, u := range strings.Split(f[3], ",") {
			if u != "" {
				members[u] = append(members[u], f[0])
			}
		}
	}
	for _, g := range adminGroups {
		if present[g] {
			info.AdminGroup = g
			break
		}
	}
	locked := map[string]bool{}
	for _, l := range strings.Fields(sections["locked"]) {
		locked[l] = true
	}
	for _, line := range strings.Split(sections["passwd"], "\n") {
		f := strings.Split(line, ":")
		if len(f) < 7 {
			continue
		}
		uid, err := strconv.Atoi(f[2])
		if err != nil {
			continue
		}
		acc := Account{Name: f[0], UID: uid, Home: f[5], Shell: f[6], Groups: members[f[0]], Locked: locked[f[0]]}
		for _, g := range acc.Groups {
			for _, ag := range adminGroups {
				if g == ag {
					acc.Admin = true
				}
			}
		}
		info.Accounts = append(info.Accounts, acc)
	}
	info.signIns(sections["who"], sections["last"])
	return info
}

// signIns reads the output of who and last.
func (info *AccountsInfo) signIns(who, last string) {
	for _, line := range strings.Split(who, "\n") {
		if m := whoLine.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			info.Online = append(info.Online, Login{User: m[1], Terminal: m[2], Since: m[3], From: m[4]})
		}
	}
	for _, line := range strings.Split(last, "\n") {
		if line = strings.TrimRight(line, " "); line != "" && !strings.HasPrefix(line, "wtmp") {
			info.Recent = append(info.Recent, line)
		}
	}
}

// cutSections splits output at its "@@name" lines, returning what comes
// before the first one and then each section by name.
func cutSections(out string) (first string, sections map[string]string) {
	sections = map[string]string{}
	parts := strings.Split("\n"+strings.ReplaceAll(out, "\r\n", "\n"), "\n@@")
	for _, part := range parts[1:] {
		head, body, _ := strings.Cut(part, "\n")
		sections[strings.TrimSpace(head)] = body
	}
	return strings.TrimPrefix(parts[0], "\n"), sections
}
