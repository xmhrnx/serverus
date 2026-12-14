package ops

import (
	"regexp"
	"strings"
)

var (
	aptLine    = regexp.MustCompile(`^(\S+?)/(\S+)\s+(\S+)\s+\S+(?:\s+\[upgradable from: (\S+)\])?`)
	dnfLine    = regexp.MustCompile(`^(\S+)\.(\S+)\s+(\S+)\s+(\S+)\s*$`)
	pacmanLine = regexp.MustCompile(`^(\S+)\s+(\S+)\s+->\s+(\S+)`)
	apkLine    = regexp.MustCompile(`^(\S+)-(\d\S*)\s+<\s+(\S+)`)
)

// parseUpdates reads a package manager's list of updates.
func parseUpdates(m, out string) []Update {
	list, security, _ := strings.Cut(out, "@@security")
	secure := map[string]bool{}
	for _, line := range strings.Split(security, "\n") {
		f := strings.Fields(line)
		switch {
		case m == "dnf" && len(f) >= 3:
			// "FEDORA-2026-abc  Important/Sec.  openssl-libs-1:3.2.1-1.fc41.x86_64"
			secure[f[len(f)-1]] = true
		case m == "zypper" && strings.Count(line, "|") >= 4:
			cols := strings.Split(line, "|")
			secure[strings.TrimSpace(cols[1])] = true
		}
	}
	var out2 []Update
	for _, line := range strings.Split(list, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "Listing") || strings.HasPrefix(line, "Last metadata") {
			continue
		}
		switch m {
		case "apt-get":
			if s := aptLine.FindStringSubmatch(line); s != nil {
				out2 = append(out2, Update{Name: s[1], To: s[3], From: s[4], Security: strings.Contains(s[2], "-security")})
			}
		case "dnf":
			if s := dnfLine.FindStringSubmatch(line); s != nil {
				u := Update{Name: s[1], To: s[3]}
				for k := range secure {
					if strings.HasPrefix(k, s[1]+"-") {
						u.Security = true
					}
				}
				out2 = append(out2, u)
			}
		case "zypper":
			cols := strings.Split(line, "|")
			if len(cols) >= 6 && strings.TrimSpace(cols[0]) == "v" {
				out2 = append(out2, Update{Name: strings.TrimSpace(cols[2]), From: strings.TrimSpace(cols[3]), To: strings.TrimSpace(cols[4])})
			}
		case "pacman":
			if s := pacmanLine.FindStringSubmatch(line); s != nil {
				out2 = append(out2, Update{Name: s[1], From: s[2], To: s[3]})
			}
		case "apk":
			if s := apkLine.FindStringSubmatch(line); s != nil {
				out2 = append(out2, Update{Name: s[1], From: s[2], To: s[3]})
			}
		}
	}
	for i := range out2 {
		if secure[out2[i].Name] {
			out2[i].Security = true
		}
	}
	return out2
}
