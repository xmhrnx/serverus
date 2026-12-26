package ops

import (
	"context"
	"strings"

	"github.com/xmhrnx/serverus/internal/transport"
)

type windowsService struct {
	Name    string `json:"n"`
	Display string `json:"d"`
	State   string `json:"s"`
	Mode    string `json:"m"`
	Exit    int64  `json:"x"`
}

const windowsServices = `ConvertTo-Json -Compress -InputObject @(Get-CimInstance Win32_Service|%{@{n=$_.Name;d=$_.DisplayName;s=$_.State;m=$_.StartMode;x=$_.ExitCode}})`

func (s Services) listWindows(ctx context.Context) ([]Service, error) {
	list, err := windowsJSON[[]windowsService](ctx, s.Exec, windowsServices)
	if err != nil {
		return nil, err
	}
	out := make([]Service, 0, len(list))
	for _, w := range list {
		out = append(out, w.service())
	}
	return out, nil
}

// neverStarted is ERROR_SERVICE_NEVER_STARTED, the exit code of a
// service that hasn't run since Windows started.
const neverStarted = 1077

func (w windowsService) service() Service {
	svc := Service{Unit: w.Name, Load: "loaded", Description: w.Display, Sub: strings.ToLower(w.State)}
	switch w.State {
	case "Running":
		svc.Active = "active"
	case "Start Pending", "Continue Pending":
		svc.Active = "activating"
	case "Stop Pending", "Pause Pending":
		svc.Active = "deactivating"
	default:
		svc.Active = "inactive"
		if w.State == "Stopped" && w.Exit != 0 && w.Exit != neverStarted {
			svc.Active = "failed"
		}
	}
	switch w.Mode {
	case "Auto", "Boot", "System":
		svc.Enabled = "enabled"
	default:
		svc.Enabled = strings.ToLower(w.Mode) // manual, disabled
	}
	return svc
}

// windowsServiceScript performs action. Not starting at boot is Manual
// rather than Disabled, which would also keep it from being started by
// hand.
func windowsServiceScript(unit string, action ServiceAction) (string, bool) {
	n := transport.PowerShellQuote(unit)
	switch action {
	case ServiceStart:
		return "Start-Service -Name " + n, true
	case ServiceStop:
		return "Stop-Service -Force -Name " + n, true
	case ServiceRestart:
		return "Restart-Service -Force -Name " + n, true
	case ServiceEnable:
		return "Set-Service -StartupType Automatic -Name " + n, true
	case ServiceDisable:
		return "Set-Service -StartupType Manual -Name " + n, true
	}
	return "", false
}

// windowsServiceLogs reads the event log's entries from the service, and
// those about it from the service manager.
const windowsServiceLogs = `$d=(Get-Service -Name $n).DisplayName
Get-WinEvent -FilterHashtable @{LogName='System','Application'} -MaxEvents 5000|?{$_.ProviderName -eq $n -or $_.ProviderName -eq $d -or ($_.ProviderName -eq 'Service Control Manager' -and "$($_.Message)".Contains($d))}|select -First $l|Sort-Object TimeCreated|%{'{0:yyyy-MM-dd HH:mm:ss}  {1}  {2}' -f $_.TimeCreated,$_.LevelDisplayName,$_.Message}`

const windowsServiceStatus = `$s=Get-Service -Name $n
Get-CimInstance Win32_Service|?{$_.Name -eq $n}|fl DisplayName,Description,State,StartMode,StartName,ProcessId,ExitCode,PathName|Out-String -Width 200
'Depends on:  '+(($s.ServicesDependedOn|%{$_.Name}) -join ', ')
'Needed by:   '+(($s.DependentServices|%{$_.Name}) -join ', ')`
