package ops

import (
	"context"
	"errors"
	"regexp"

	"github.com/xmhrnx/serverus/internal/transport"
)

// ErrWindowsInstall is returned by Upgrade on Windows: Windows Update
// refuses to install anything asked for over a remote connection.
var ErrWindowsInstall = errors.New("Windows installs updates only from its own Settings, under Windows Update")

type windowsUpdates struct {
	Reboot  bool `json:"r"`
	Updates []struct {
		Title    string `json:"t"`
		Security bool   `json:"s"`
	} `json:"u"`
}

// searchWindows asks Windows Update for what's missing; online looks for
// new updates rather than using the last search's results. The number
// is the category of security updates.
func (u Updates) searchWindows(ctx context.Context, online bool) (windowsUpdates, error) {
	flag := "$false"
	if online {
		flag = "$true"
	}
	return windowsJSON[windowsUpdates](ctx, u.Exec, `$s=(New-Object -ComObject Microsoft.Update.Session).CreateUpdateSearcher();$s.Online=`+flag+`
$u=@($s.Search('IsInstalled=0 and IsHidden=0').Updates|%{@{t=$_.Title;s=(@($_.Categories|%{$_.CategoryID}) -contains '0fa1201d-4330-4fa8-8ae9-b877473b6441')}})
@{u=$u;r=[bool](New-Object -ComObject Microsoft.Update.SystemInfo).RebootRequired}|ConvertTo-Json -Compress -Depth 4`)
}

var kbNumber = regexp.MustCompile(`\bKB\d+\b`)

func (w windowsUpdates) pending() Pending {
	p := Pending{Manager: "Windows Update", RebootPending: w.Reboot, ListOnly: true}
	for _, u := range w.Updates {
		p.Updates = append(p.Updates, Update{Name: u.Title, To: kbNumber.FindString(u.Title), Security: u.Security})
	}
	return p
}

// windowsTasks lists the scheduled tasks but for the hundreds that are
// part of Windows.
const windowsTasks = `ConvertTo-Json -Compress -InputObject @(Get-ScheduledTask|?{$_.TaskPath -notlike '\Microsoft\*' -and "$($_.State)" -ne 'Disabled'}|%{$i=$_|Get-ScheduledTaskInfo -ErrorAction SilentlyContinue
$f={param($d)if($d -and $d.Year -gt 2000){'{0:ddd d MMM HH:mm}' -f $d}else{''}}
@{Unit=$_.TaskPath.Trim('\')+$(if($_.TaskPath -ne '\'){'\'})+$_.TaskName;Activates=(@($_.Actions|%{"$($_.Execute) $($_.Arguments)".Trim()}) -join '; ');Next=(&$f $i.NextRunTime);Last=(&$f $i.LastRunTime)}})`

func (s Schedules) timersWindows(ctx context.Context) ([]Timer, error) {
	return windowsJSON[[]Timer](ctx, s.Exec, windowsTasks)
}

// learnWindowsMAC finds the network card with the address the connection
// came in on.
func learnWindowsMAC(ctx context.Context, ex transport.Executor) string {
	out, _ := runWindows(ctx, ex, `$a=($env:SSH_CONNECTION -split ' ')[2]
(Get-NetIPAddress|?{($_.IPAddress -split '%')[0] -eq ($a -split '%')[0]}|select -First 1|Get-NetAdapter).MacAddress`, nil)
	return out
}
