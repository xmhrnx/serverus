package ops

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/xmhrnx/serverus/internal/transport"
)

// List returns every service the system knows, with its boot state.
func (s Services) List(ctx context.Context) ([]Service, error) {
	switch s.OS {
	case "darwin":
		return s.listMac(ctx)
	case "windows":
		return s.listWindows(ctx)
	}
	const cmd = `{ command -v systemctl >/dev/null && [ -d /run/systemd/system ]; } || { echo NOSYSTEMD; exit 0; }
systemctl list-units --type=service --all --no-pager --no-legend --plain 2>/dev/null
echo @@files
systemctl list-unit-files --type=service --no-pager --no-legend 2>/dev/null`
	out, err := run(ctx, s.Exec, cmd)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(strings.TrimSpace(out), "NOSYSTEMD") {
		return nil, ErrNoSystemd
	}
	units, files, _ := strings.Cut(out, "@@files")
	return parseServices(units, files), nil
}

// Do performs action on unit, through sudo when needed.
func (s Services) Do(ctx context.Context, unit string, action ServiceAction) error {
	switch s.OS {
	case "darwin":
		_, err := runPrivileged(ctx, s.Exec, macServiceCommand(unit, action))
		return err
	case "windows":
		script, ok := windowsServiceScript(unit, action)
		if !ok {
			return fmt.Errorf("Windows services can't %s", action)
		}
		_, err := runWindows(ctx, s.Exec, script, nil)
		return err
	}
	_, err := runPrivileged(ctx, s.Exec, fmt.Sprintf("systemctl %s %s", action, Quote(unit)))
	return err
}

// Logs returns the unit's latest log lines.
func (s Services) Logs(ctx context.Context, unit string, lines int) (string, error) {
	switch s.OS {
	case "darwin":
		return run(ctx, s.Exec, "sh -c "+Quote(macServiceLogs(unit, lines)))
	case "windows":
		return runWindows(ctx, s.Exec, fmt.Sprintf("$n=%s;$l=%d\n", transport.PowerShellQuote(unit), lines)+windowsServiceLogs, nil)
	}
	return runPrivileged(ctx, s.Exec, fmt.Sprintf("journalctl -u %s -n %d --no-pager -o short-iso", Quote(unit), lines))
}

// Status returns "systemctl status" for unit, or what the system has
// like it.
func (s Services) Status(ctx context.Context, unit string) (string, error) {
	switch s.OS {
	case "darwin":
		return run(ctx, s.Exec, "launchctl print "+Quote(unit))
	case "windows":
		return runWindows(ctx, s.Exec, "$n="+transport.PowerShellQuote(unit)+"\n"+windowsServiceStatus, nil)
	}
	out, err := run(ctx, s.Exec, fmt.Sprintf("systemctl status %s --no-pager -n 0", Quote(unit)))
	var ce *CommandError
	if errors.As(err, &ce) && out != "" {
		return out, nil // status exits non-zero for stopped units
	}
	return out, err
}
