package ops

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/xmhrnx/serverus/internal/transport"
)

type windowsAccounts struct {
	Group string `json:"g"` // the administrators' name in Windows' language
	Users []struct {
		Name    string `json:"n"`
		SID     string `json:"s"`
		Enabled bool   `json:"e"`
		Admin   bool   `json:"a"`
		Home    string `json:"h"`
		Last    string `json:"l"`
	} `json:"u"`
	Sessions []string `json:"q"` // quser's lines
}

// Groups are found by their well-known SIDs, as their names are
// translated.
const (
	administratorsSID = "S-1-5-32-544"
	usersSID          = "S-1-5-32-545"
)

const windowsListUsers = `$m=@();try{$m=@(Get-LocalGroupMember -SID ` + administratorsSID + `|%{"$($_.SID)"})}catch{}
$h=@{};try{Get-CimInstance Win32_UserProfile|%{$h[$_.SID]=$_.LocalPath}}catch{}
$q=@();try{$q=@(quser.exe 2>$null|%{"$_"})}catch{}
$u=@(Get-LocalUser|%{$s="$($_.SID)";@{n=$_.Name;s=$s;e=$_.Enabled;a=($m -contains $s);h=$h[$s];l=$(if($_.LastLogon){'{0:yyyy-MM-dd HH:mm}' -f $_.LastLogon}else{''})}})
@{g=(Get-LocalGroup -SID ` + administratorsSID + `).Name;u=$u;q=$q}|ConvertTo-Json -Compress -Depth 4`

func (a Accounts) listWindows(ctx context.Context) (AccountsInfo, error) {
	w, err := windowsJSON[windowsAccounts](ctx, a.Exec, windowsListUsers)
	if err != nil {
		return AccountsInfo{}, err
	}
	return w.info(), nil
}

// windowsSession starts Login.Terminal; the session's number follows.
const windowsSession = "session "

// quserLine is a user, the session's name (empty when disconnected), its
// number, state, idle time and sign-in time.
var quserLine = regexp.MustCompile(`^[ >]?(\S+)\s+(?:(\S+)\s+)?(\d+)\s+(\S+)\s+(\S+)\s+(\S.*)$`)

func (w windowsAccounts) info() AccountsInfo {
	info := AccountsInfo{AdminGroup: w.Group}
	for _, u := range w.Users {
		// The last part of a SID is the account's number: 500 is
		// Administrator, and those people make start at 1000.
		rid, _ := strconv.Atoi(u.SID[strings.LastIndexByte(u.SID, '-')+1:])
		acc := Account{Name: u.Name, UID: rid, Home: u.Home, Admin: u.Admin, Locked: !u.Enabled, Regular: rid >= 1000 || u.Enabled}
		if u.Admin {
			acc.Groups = []string{w.Group}
		}
		info.Accounts = append(info.Accounts, acc)
		if u.Last != "" {
			info.Recent = append(info.Recent, u.Last+"  "+u.Name)
		}
	}
	slices.Sort(info.Recent)
	slices.Reverse(info.Recent)
	for _, line := range w.Sessions {
		if m := quserLine.FindStringSubmatch(strings.TrimRight(line, " \r")); m != nil {
			info.Online = append(info.Online, Login{User: m[1], Terminal: windowsSession + m[3], Since: m[6], From: m[2]})
		}
	}
	return info
}

var windowsName = regexp.MustCompile(`^[^"/\\\[\]:;|=,+*?<>@\x00-\x1f]{1,20}$`)

func (a Accounts) addWindows(ctx context.Context, name, password string, admin bool) error {
	if !windowsName.MatchString(name) || strings.Trim(name, ". ") == "" {
		return errors.New(`a user name is up to 20 characters, without " / \ [ ] : ; | = , + * ? < > @`)
	}
	script := "$n=" + transport.PowerShellQuote(name) + "\n" + readPassword +
		"if($w){$u=New-LocalUser -Name $n -Password $w}else{$u=New-LocalUser -Name $n -NoPassword}\nAdd-LocalGroupMember -SID " + usersSID + " -Member $n"
	if admin {
		script += "\nAdd-LocalGroupMember -SID " + administratorsSID + " -Member $n"
	}
	_, err := runWindows(ctx, a.Exec, script, []byte(password+"\n"))
	return err
}

func (a Accounts) setAdminWindows(ctx context.Context, name string, admin bool) error {
	verb := "Remove"
	if admin {
		verb = "Add"
	}
	_, err := runWindows(ctx, a.Exec, verb+"-LocalGroupMember -SID "+administratorsSID+" -Member "+transport.PowerShellQuote(name), nil)
	return err
}

// windowsRemoveUser deletes the profile, which has the home folder, once
// the account is gone.
const windowsRemoveUser = `$s="$((Get-LocalUser -Name $n).SID)"
Remove-LocalUser -Name $n
Get-CimInstance Win32_UserProfile|?{$_.SID -eq $s}|Remove-CimInstance`
