package ops

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"
)

type windowsProcess struct {
	PID     int32   `json:"i"`
	PPID    int32   `json:"p"`
	Name    string  `json:"n"`
	Command string  `json:"c"`
	User    string  `json:"u"`
	CPU     float64 `json:"l"`
	Memory  float64 `json:"m"`
	RSS     uint64  `json:"r"`
	Elapsed int64   `json:"e"`
}

// windowsProcesses lists the processes but for the listing's own and the
// shell that started it. Only administrators can see whose they are.
const windowsProcesses = `$m=(Get-CimInstance Win32_OperatingSystem).TotalVisibleMemorySize*1024
$l=@{};Get-CimInstance Win32_PerfFormattedData_PerfProc_Process -ErrorAction SilentlyContinue|%{$l[[int]$_.IDProcess]=$_.PercentProcessorTime}
$u=@{};try{Get-Process -IncludeUserName|%{$u[[int]$_.Id]=$_.UserName}}catch{}
$a=@(Get-CimInstance Win32_Process);$t=Get-Date
$s=($a|?{$_.ProcessId -eq $PID}).ParentProcessId
ConvertTo-Json -Compress -InputObject @($a|?{$_.ProcessId -and $_.ProcessId -ne $PID -and $_.ProcessId -ne $s}|%{$i=[int]$_.ProcessId
@{i=$i;p=$_.ParentProcessId;n=$_.Name;c=$_.CommandLine;u=$u[$i];l=$l[$i];r=$_.WorkingSetSize;m=100*$_.WorkingSetSize/$m;e=$(if($_.CreationDate){[int64]($t-$_.CreationDate).TotalSeconds}else{0})}})`

func (p RemoteProcesses) listWindows(ctx context.Context) ([]Process, error) {
	list, err := windowsJSON[[]windowsProcess](ctx, p.Exec, windowsProcesses)
	if err != nil {
		return nil, err
	}
	procs := make([]Process, 0, len(list))
	for _, w := range list {
		procs = append(procs, Process{
			PID: w.PID, PPID: w.PPID, User: w.User, CPU: w.CPU, Memory: w.Memory, RSS: w.RSS,
			Elapsed: time.Duration(w.Elapsed) * time.Second, Name: w.Name, Command: cmp.Or(w.Command, w.Name),
		})
	}
	slices.SortStableFunc(procs, func(a, b Process) int {
		return cmp.Or(cmp.Compare(b.CPU, a.CPU), cmp.Compare(b.RSS, a.RSS))
	})
	return procs[:min(len(procs), processLimit)], nil
}

// endWindows ends the process: Windows has no signals to ask it with.
func (p RemoteProcesses) endWindows(ctx context.Context, pid int32, sig Signal) error {
	if sig == SignalHup {
		return fmt.Errorf("Windows has no SIG%s", sig)
	}
	_, err := runWindows(ctx, p.Exec, fmt.Sprintf("if(!(Get-Process -Id %d -ErrorAction SilentlyContinue)){throw 'no such process'}\nStop-Process -Force -Id %d", pid, pid), nil)
	return err
}
