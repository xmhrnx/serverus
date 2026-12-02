package ops

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/xmhrnx/serverus/internal/transport"
)

// Update is a package with a newer version available.
type Update struct {
	Name     string
	From, To string // versions; From is "" when the manager doesn't say
	Security bool
}

// Updates lists and installs a Linux server's package updates, with
// whichever package manager it has: apt, dnf, zypper, pacman or apk.
type Updates struct {
	Exec transport.Executor
}

// ErrNoPackageManager is returned on servers without a known package
// manager.
var ErrNoPackageManager = errors.New("no supported package manager (apt, dnf, zypper, pacman or apk) on this server")

// Pending is what Check found: the package manager, its updates, and
// whether the server waits for a restart to finish earlier ones.
type Pending struct {
	Manager       string
	Updates       []Update
	RebootPending bool
}

// Security counts the security updates.
func (p Pending) Security() int {
	n := 0
	for _, u := range p.Updates {
		if u.Security {
			n++
		}
	}
	return n
}

// managerScript prints the package manager's name first.
const managerScript = `for m in apt-get dnf zypper pacman apk; do command -v $m >/dev/null 2>&1 && { echo $m; exit 0; }; done; echo none`

// Check lists the available updates from the package lists the server
// already has; Refresh downloads fresh ones first.
func (u Updates) Check(ctx context.Context) (Pending, error) {
	m, err := u.manager(ctx)
	if err != nil {
		return Pending{}, err
	}
	var cmd string
	switch m {
	case "apt-get":
		cmd = "apt list --upgradable 2>/dev/null"
	case "dnf":
		cmd = "dnf -q check-update 2>/dev/null; echo @@security; dnf -q updateinfo list --security 2>/dev/null"
	case "zypper":
		cmd = "zypper -q --non-interactive list-updates 2>/dev/null; echo @@security; zypper -q --non-interactive list-patches --category security 2>/dev/null"
	case "pacman":
		cmd = "{ command -v checkupdates >/dev/null && checkupdates; } 2>/dev/null || pacman -Qu 2>/dev/null"
	case "apk":
		cmd = "apk version -l '<' 2>/dev/null"
	}
	out, err := run(ctx, u.Exec, "sh -c "+Quote(cmd+"; exit 0"))
	if err != nil {
		return Pending{}, err
	}
	p := Pending{Manager: managerName(m), Updates: parseUpdates(m, out)}
	reboot, _ := run(ctx, u.Exec, "sh -c "+Quote(`[ -f /var/run/reboot-required ] && echo yes; command -v needs-restarting >/dev/null && { needs-restarting -r >/dev/null 2>&1 || echo yes; }; exit 0`))
	p.RebootPending = strings.Contains(reboot, "yes")
	return p, nil
}

// Refresh downloads the package lists, as root.
func (u Updates) Refresh(ctx context.Context) error {
	m, err := u.manager(ctx)
	if err != nil {
		return err
	}
	cmd := map[string]string{
		"apt-get": "apt-get update -q", "dnf": "dnf -q makecache", "zypper": "zypper -q --non-interactive refresh",
		"pacman": "pacman -Sy --noconfirm", "apk": "apk update -q",
	}[m]
	_, err = runAsRoot(ctx, u.Exec, cmd)
	return err
}

// Upgrade installs the given packages' updates, or every update when
// names is empty, as root.
func (u Updates) Upgrade(ctx context.Context, names ...string) (string, error) {
	m, err := u.manager(ctx)
	if err != nil {
		return "", err
	}
	pkgs := ""
	for _, n := range names {
		pkgs += " " + Quote(n)
	}
	var cmd string
	switch m {
	case "apt-get":
		cmd = "DEBIAN_FRONTEND=noninteractive apt-get -y -q -o Dpkg::Options::=--force-confold upgrade"
		if pkgs != "" {
			cmd = "DEBIAN_FRONTEND=noninteractive apt-get -y -q -o Dpkg::Options::=--force-confold install --only-upgrade" + pkgs
		}
	case "dnf":
		cmd = "dnf -y -q upgrade" + pkgs
	case "zypper":
		cmd = "zypper -q --non-interactive update" + pkgs
	case "pacman":
		cmd = "pacman -Syu --noconfirm"
		if pkgs != "" {
			cmd = "pacman -S --noconfirm" + pkgs
		}
	case "apk":
		cmd = "apk upgrade -q"
		if pkgs != "" {
			cmd = "apk add -u -q" + pkgs
		}
	}
	return runAsRoot(ctx, u.Exec, cmd+" 2>&1")
}

func (u Updates) manager(ctx context.Context) (string, error) {
	out, err := run(ctx, u.Exec, "sh -c "+Quote(managerScript))
	if err != nil {
		return "", err
	}
	m := strings.TrimSpace(out)
	if m == "none" || m == "" {
		return "", ErrNoPackageManager
	}
	return m, nil
}

func managerName(m string) string {
	if m == "apt-get" {
		return "apt"
	}
	return m
}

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
