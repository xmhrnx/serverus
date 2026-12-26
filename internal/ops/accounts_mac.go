package ops

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func (a Accounts) listMac(ctx context.Context) (AccountsInfo, error) {
	const script = `dscacheutil -q user; echo @@group; dscacheutil -q group; echo @@locked; dscl . -list /Users AuthenticationAuthority 2>/dev/null | awk '/DisabledUser/{print $1}'; echo @@who; who; echo @@last; last -25; exit 0`
	out, err := run(ctx, a.Exec, "LC_ALL=C sh -c "+Quote(script))
	if err != nil {
		return AccountsInfo{}, err
	}
	return parseMacAccounts(out), nil
}

// parseMacAccounts reads dscacheutil's users and groups, blocks of "key:
// value" lines with an empty line between them.
func parseMacAccounts(out string) AccountsInfo {
	users, sections := cutSections(out)
	members := map[string][]string{}
	for _, g := range cacheBlocks(sections["group"]) {
		for u := range strings.FieldsSeq(g["users"]) {
			members[u] = append(members[u], g["name"])
		}
	}
	locked := strings.Fields(sections["locked"])
	info := AccountsInfo{AdminGroup: "admin"}
	for _, u := range cacheBlocks(users) {
		name := u["name"]
		uid, err := strconv.Atoi(u["uid"])
		if err != nil || slices.ContainsFunc(info.Accounts, func(x Account) bool { return x.Name == name }) {
			continue
		}
		info.Accounts = append(info.Accounts, Account{
			Name: name, UID: uid, Home: u["dir"], Shell: u["shell"], Groups: members[name],
			Admin: slices.Contains(members[name], "admin"), Locked: slices.Contains(locked, name),
			// People's accounts start at 501; nobody is -2.
			Regular: uid > 500 && uid < 1<<31 && !strings.HasPrefix(name, "_"),
		})
	}
	info.signIns(sections["who"], sections["last"])
	return info
}

func cacheBlocks(out string) []map[string]string {
	var blocks []map[string]string
	for block := range strings.SplitSeq(out, "\n\n") {
		m := map[string]string{}
		for line := range strings.SplitSeq(block, "\n") {
			if k, v, ok := strings.Cut(line, ":"); ok {
				m[strings.TrimSpace(k)] = strings.TrimSpace(v)
			}
		}
		if m["name"] != "" {
			blocks = append(blocks, m)
		}
	}
	return blocks
}

func (a Accounts) addMac(ctx context.Context, name, password string, admin bool) error {
	cmd := "sysadminctl -addUser " + Quote(name)
	if admin {
		cmd += " -admin"
	}
	// sysadminctl exits with 0 whatever happens, so look for the user;
	// it also leaves making the home folder to the first sign-in.
	cmd = "id " + Quote(name) + " >/dev/null 2>&1 && { echo 'the user already exists' >&2; exit 1; }; m=$(" + cmd + " 2>&1); id " + Quote(name) +
		` >/dev/null 2>&1 || { echo "$m" >&2; exit 1; }; createhomedir -c -u ` + Quote(name) + " >/dev/null 2>&1; exit 0"
	if _, err := runAsRoot(ctx, a.Exec, cmd); err != nil {
		return err
	}
	if password == "" {
		return nil
	}
	if err := a.setPasswordMac(ctx, name, password); err != nil {
		return fmt.Errorf("the user was made, but its password wasn't set: %w", err)
	}
	return nil
}

// setPasswordMac reads the password from stdin, so it's in no shell's
// command line; dscl itself only takes it as an argument.
func (a Accounts) setPasswordMac(ctx context.Context, name, password string) error {
	if password == "" {
		return errors.New("enter a password")
	}
	_, err := runAsRootInput(ctx, a.Exec, "IFS= read -r p; dscl . -passwd "+Quote("/Users/"+name)+` "$p"`, []byte(password+"\n"))
	return err
}

func (a Accounts) setLockedMac(ctx context.Context, name string, locked bool) error {
	flag := "-enableuser"
	if locked {
		flag = "-disableuser"
	}
	_, err := runAsRoot(ctx, a.Exec, "pwpolicy -u "+Quote(name)+" "+flag)
	return err
}

func (a Accounts) setAdminMac(ctx context.Context, name string, admin bool) error {
	flag := "-d"
	if admin {
		flag = "-a"
	}
	_, err := runAsRoot(ctx, a.Exec, "dseditgroup -o edit "+flag+" "+Quote(name)+" -t user admin")
	return err
}

func (a Accounts) removeMac(ctx context.Context, name string) error {
	_, err := runAsRoot(ctx, a.Exec, "m=$(sysadminctl -deleteUser "+Quote(name)+" 2>&1); if id "+Quote(name)+` >/dev/null 2>&1; then echo "$m" >&2; exit 1; fi`)
	return err
}
