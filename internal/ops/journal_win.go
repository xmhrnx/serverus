package ops

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/xmhrnx/serverus/internal/transport"
)

type windowsEvent struct {
	Time    int64  `json:"t"` // Unix milliseconds
	Level   int    `json:"l"`
	Source  string `json:"s"`
	Log     string `json:"g"`
	Message string `json:"m"`
}

// readWindows searches the System and Application event logs.
func (j Journal) readWindows(ctx context.Context, q LogQuery) ([]LogEntry, error) {
	list, err := windowsJSON[[]windowsEvent](ctx, j.Exec, windowsLogScript(q))
	if err != nil {
		return nil, err
	}
	entries := make([]LogEntry, 0, len(list))
	for _, e := range list {
		entries = append(entries, e.entry())
	}
	return entries, nil
}

func windowsLogScript(q LogQuery) string {
	filter := "LogName='System','Application'"
	// Level 0 is unspecified, which Windows shows as information.
	if q.Priority >= 0 && q.Priority <= 3 {
		filter += ";Level=1,2"
	} else if q.Priority == 4 || q.Priority == 5 {
		filter += ";Level=1,2,3"
	}
	if d, ok := sinceDuration(q.Since); ok {
		filter += fmt.Sprintf(";StartTime=(Get-Date).AddMinutes(-%d)", int(d.Minutes()))
	} else if q.Since == "today" {
		filter += ";StartTime=(Get-Date).Date"
	}
	where := ""
	if q.Unit != "" {
		where += "|?{$_.ProviderName -like ('*'+[WildcardPattern]::Escape(" + transport.PowerShellQuote(q.Unit) + ")+'*')}"
	}
	if q.Grep != "" {
		where += `|?{"$($_.Message)" -like ('*'+[WildcardPattern]::Escape(` + transport.PowerShellQuote(q.Grep) + ")+'*')}"
	}
	// Finding nothing is an error to Get-WinEvent.
	return fmt.Sprintf(`try{$e=@(Get-WinEvent -FilterHashtable @{%s}%s|select -First %d)}catch{if($_.FullyQualifiedErrorId -notlike 'NoMatchingEventsFound*'){throw};$e=@()}
[array]::Reverse($e)
ConvertTo-Json -Compress -InputObject @($e|%%{@{t=([DateTimeOffset]$_.TimeCreated).ToUnixTimeMilliseconds();l=$_.Level;s=$_.ProviderName;g=$_.LogName;m="$($_.Message)"}})`, filter, where, q.Lines)
}

func (e windowsEvent) entry() LogEntry {
	priority := map[int]int{1: 2, 2: 3, 3: 4, 5: 7}[e.Level]
	if priority == 0 {
		priority = 6
	}
	return LogEntry{
		Time: time.UnixMilli(e.Time), Priority: priority, Source: e.Source, Unit: e.Log,
		Message: strings.Join(strings.Fields(e.Message), " "),
	}
}
