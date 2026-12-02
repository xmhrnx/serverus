package ops

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/xmhrnx/serverus/internal/transport"
)

// Account is a user on the server.
type Account struct {
	Name   string
	UID    int
	Home   string
	Shell  string
	Groups []string
	// Admin is set for members of sudo, wheel or admin.
	Admin  bool
	Locked bool
}

// Person reports whether the account is someone's rather than a system
// service's: root, or a regular user who can sign in.
func (a Account) Person() bool {
	if a.UID == 0 {
		return true
	}
	return a.UID >= 1000 && a.UID < 65534 && !strings.HasSuffix(a.Shell, "nologin") && !strings.HasSuffix(a.Shell, "/false")
}

// Login is someone signed in now.
type Login struct {
	User, Terminal, Since, From string
}

// AccountsInfo is the server's users, who's signed in and the recent
// sign-ins.
type AccountsInfo struct {
	Accounts []Account
	Online   []Login
	Recent   []string // lines of last
	// AdminGroup is the group that grants sudo here: sudo or wheel.
	AdminGroup string
}

// Accounts manages a Linux server's users.
type Accounts struct {
	Exec transport.Executor
}

// adminGroups grant administrator rights through sudo.
var adminGroups = []string{"sudo", "wheel", "admin"}

// List reads the users, sessions and recent sign-ins.
func (a Accounts) List(ctx context.Context) (AccountsInfo, error) {
	const script = `getent passwd; echo @@group; getent group; echo @@locked; sudo -n passwd -Sa 2>/dev/null | awk '$2=="L"||$2=="LK"{print $1}'; echo @@who; who; echo @@last; last -n 25 -w 2>/dev/null | head -n 25; exit 0`
	out, err := run(ctx, a.Exec, "sh -c "+Quote(script))
	if err != nil {
		return AccountsInfo{}, err
	}
	return parseAccounts(out), nil
}

var whoLine = regexp.MustCompile(`^(\S+)\s+(\S+)\s+(\d{4}-\d\d-\d\d \d\d:\d\d|\w{3}\s+\d+\s+\d\d:\d\d)\s*(?:\((.*)\))?`)

func parseAccounts(out string) AccountsInfo {
	// The passwd lines come first, then sections introduced by "@@name".
	sections := map[string]string{}
	parts := strings.Split(out, "\n@@")
	sections["passwd"] = parts[0]
	for _, part := range parts[1:] {
		head, body, _ := strings.Cut(part, "\n")
		sections[strings.TrimSpace(head)] = body
	}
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
	for _, line := range strings.Split(sections["who"], "\n") {
		if m := whoLine.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			info.Online = append(info.Online, Login{User: m[1], Terminal: m[2], Since: m[3], From: m[4]})
		}
	}
	for _, line := range strings.Split(sections["last"], "\n") {
		if line = strings.TrimRight(line, " "); line != "" && !strings.HasPrefix(line, "wtmp") {
			info.Recent = append(info.Recent, line)
		}
	}
	return info
}

var validName = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)

// ErrBadUserName is returned for names useradd won't take.
var ErrBadUserName = errors.New("a user name is lowercase letters, digits, - and _, starting with a letter, up to 32 long")

// Add creates name with a home folder and password, an administrator
// when admin is set (in group, sudo or wheel), as root.
func (a Accounts) Add(ctx context.Context, name, password string, admin bool, group string) error {
	if !validName.MatchString(name) {
		return ErrBadUserName
	}
	if _, err := runAsRoot(ctx, a.Exec, "useradd -m -s /bin/bash "+Quote(name)); err != nil {
		return err
	}
	if password != "" {
		if _, err := runAsRootInput(ctx, a.Exec, "chpasswd", []byte(name+":"+password+"\n")); err != nil {
			return fmt.Errorf("the user was made, but its password wasn't set: %w", err)
		}
	}
	if admin && group != "" {
		return a.SetAdmin(ctx, name, true, group)
	}
	return nil
}

// SetPassword changes name's password, as root.
func (a Accounts) SetPassword(ctx context.Context, name, password string) error {
	_, err := runAsRootInput(ctx, a.Exec, "chpasswd", []byte(name+":"+password+"\n"))
	return err
}

// SetLocked locks or unlocks name's password, as root.
func (a Accounts) SetLocked(ctx context.Context, name string, locked bool) error {
	flag := "-U"
	if locked {
		flag = "-L"
	}
	_, err := runAsRoot(ctx, a.Exec, "usermod "+flag+" "+Quote(name))
	return err
}

// SetAdmin adds name to group (sudo or wheel), or takes it out.
func (a Accounts) SetAdmin(ctx context.Context, name string, admin bool, group string) error {
	cmd := "usermod -aG " + Quote(group) + " " + Quote(name)
	if !admin {
		cmd = "gpasswd -d " + Quote(name) + " " + Quote(group)
	}
	_, err := runAsRoot(ctx, a.Exec, cmd)
	return err
}

// Remove deletes name and its home folder, as root.
func (a Accounts) Remove(ctx context.Context, name string) error {
	_, err := runAsRoot(ctx, a.Exec, "userdel -r "+Quote(name))
	return err
}

// EndSession signs out whoever is on terminal, as root.
func (a Accounts) EndSession(ctx context.Context, terminal string) error {
	_, err := runAsRoot(ctx, a.Exec, "pkill -KILL -t "+Quote(terminal))
	return err
}
