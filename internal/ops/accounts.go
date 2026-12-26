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
	// Regular is set for someone's account where user numbers don't
	// tell, on macOS and Windows.
	Regular bool
}

// Person reports whether the account is someone's rather than a system
// service's: root, or a regular user who can sign in.
func (a Account) Person() bool {
	if a.UID == 0 || a.Regular {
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

// Accounts manages a server's users. OS is the server's, as
// runtime.GOOS names it; "" is Linux.
type Accounts struct {
	Exec transport.Executor
	OS   string
}

// adminGroups grant administrator rights through sudo.
var adminGroups = []string{"sudo", "wheel", "admin"}

// List reads the users, sessions and recent sign-ins.
func (a Accounts) List(ctx context.Context) (AccountsInfo, error) {
	switch a.OS {
	case "darwin":
		return a.listMac(ctx)
	case "windows":
		return a.listWindows(ctx)
	}
	const script = `getent passwd; echo @@group; getent group; echo @@locked; sudo -n passwd -Sa 2>/dev/null | awk '$2=="L"||$2=="LK"{print $1}'; echo @@who; who; echo @@last; last -n 25 -w 2>/dev/null | head -n 25; exit 0`
	out, err := run(ctx, a.Exec, "sh -c "+Quote(script))
	if err != nil {
		return AccountsInfo{}, err
	}
	return parseAccounts(out), nil
}

var validName = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)

// ErrBadUserName is returned for names useradd won't take.
var ErrBadUserName = errors.New("a user name is lowercase letters, digits, - and _, starting with a letter, up to 32 long")

// checkPassword refuses line breaks: passwords are handed over as lines,
// so what follows one would be read as something else.
func checkPassword(p string) error {
	if strings.ContainsAny(p, "\r\n\x00") {
		return errors.New("a password can't contain line breaks")
	}
	return nil
}

// Add creates name with a home folder and password, an administrator
// when admin is set (in group, sudo or wheel), as root.
func (a Accounts) Add(ctx context.Context, name, password string, admin bool, group string) error {
	if err := checkPassword(password); err != nil {
		return err
	}
	if a.OS == "windows" {
		return a.addWindows(ctx, name, password, admin)
	}
	if !validName.MatchString(name) {
		return ErrBadUserName
	}
	if a.OS == "darwin" {
		return a.addMac(ctx, name, password, admin)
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
	if err := checkPassword(password); err != nil {
		return err
	}
	switch a.OS {
	case "darwin":
		return a.setPasswordMac(ctx, name, password)
	case "windows":
		_, err := runWindows(ctx, a.Exec, readPassword+"Set-LocalUser -Name "+transport.PowerShellQuote(name)+" -Password $w", []byte(password+"\n"))
		return err
	}
	_, err := runAsRootInput(ctx, a.Exec, "chpasswd", []byte(name+":"+password+"\n"))
	return err
}

// SetLocked locks or unlocks name's password, as root.
func (a Accounts) SetLocked(ctx context.Context, name string, locked bool) error {
	switch a.OS {
	case "darwin":
		return a.setLockedMac(ctx, name, locked)
	case "windows":
		verb := "Enable"
		if locked {
			verb = "Disable"
		}
		_, err := runWindows(ctx, a.Exec, verb+"-LocalUser -Name "+transport.PowerShellQuote(name), nil)
		return err
	}
	flag := "-U"
	if locked {
		flag = "-L"
	}
	_, err := runAsRoot(ctx, a.Exec, "usermod "+flag+" "+Quote(name))
	return err
}

// SetAdmin adds name to group (sudo or wheel), or takes it out.
func (a Accounts) SetAdmin(ctx context.Context, name string, admin bool, group string) error {
	switch a.OS {
	case "darwin":
		return a.setAdminMac(ctx, name, admin)
	case "windows":
		return a.setAdminWindows(ctx, name, admin)
	}
	cmd := "usermod -aG " + Quote(group) + " " + Quote(name)
	if !admin {
		cmd = "gpasswd -d " + Quote(name) + " " + Quote(group)
	}
	_, err := runAsRoot(ctx, a.Exec, cmd)
	return err
}

// Remove deletes name and its home folder, as root.
func (a Accounts) Remove(ctx context.Context, name string) error {
	switch a.OS {
	case "darwin":
		return a.removeMac(ctx, name)
	case "windows":
		_, err := runWindows(ctx, a.Exec, "$n="+transport.PowerShellQuote(name)+"\n"+windowsRemoveUser, nil)
		return err
	}
	_, err := runAsRoot(ctx, a.Exec, "userdel -r "+Quote(name))
	return err
}

// EndSession signs out whoever is on terminal, as root.
func (a Accounts) EndSession(ctx context.Context, terminal string) error {
	if a.OS == "windows" {
		id, err := strconv.Atoi(strings.TrimPrefix(terminal, windowsSession))
		if err != nil {
			return fmt.Errorf("unknown session %q", terminal)
		}
		_, err = runWindows(ctx, a.Exec, fmt.Sprintf("logoff.exe %d;exit $LASTEXITCODE", id), nil)
		return err
	}
	_, err := runAsRoot(ctx, a.Exec, "pkill -KILL -t "+Quote(terminal))
	return err
}
