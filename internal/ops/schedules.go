package ops

import (
	"context"
	"errors"
	"strings"

	"github.com/xmhrnx/serverus/internal/transport"
)

// CronJob is a line of a crontab.
type CronJob struct {
	Schedule string // "*/5 * * * *" or "@daily"
	Command  string
	Comment  bool // a commented-out job
}

// ErrNoCron is returned on servers without cron.
var ErrNoCron = errors.New("cron isn't installed on this server")

// Timer is a systemd timer or a Windows scheduled task.
type Timer struct {
	Unit, Activates, Next, Last string
}

// Schedules is a server's scheduled jobs: a crontab and systemd timers,
// or Windows' scheduled tasks. OS is the server's, as runtime.GOOS names
// it; "" is Linux.
type Schedules struct {
	Exec transport.Executor
	OS   string
}

// Crontab returns the user's crontab, or root's when root is set, as
// text; "" when there's none.
func (s Schedules) Crontab(ctx context.Context, root bool) (string, error) {
	if s.OS == "windows" {
		return "", ErrNoCron
	}
	cmd := "crontab -l 2>&1 || true"
	var out string
	var err error
	if root {
		out, err = runAsRoot(ctx, s.Exec, cmd)
	} else {
		out, err = run(ctx, s.Exec, "sh -c "+Quote(cmd))
	}
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(strings.TrimSpace(out), "no crontab for") {
		return "", nil
	}
	if strings.Contains(out, "command not found") || strings.Contains(out, "crontab: not found") {
		return "", ErrNoCron
	}
	return out, nil
}

// SaveCrontab replaces the crontab with text, checked by crontab, which
// refuses a bad schedule.
func (s Schedules) SaveCrontab(ctx context.Context, root bool, text string) error {
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	if root {
		_, err := runAsRootInput(ctx, s.Exec, "crontab -", []byte(text))
		return err
	}
	in, ok := s.Exec.(transport.InputRunner)
	if !ok {
		return transport.ErrUnsupported
	}
	res, err := in.RunInput(ctx, "crontab -", []byte(text))
	if err != nil {
		return err
	}
	return resultError("crontab -", res)
}

// ParseCrontab lists the jobs in a crontab.
func ParseCrontab(text string) []CronJob {
	var jobs []CronJob
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		job := CronJob{}
		if strings.HasPrefix(line, "#") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "#"))
			job.Comment = true
		}
		f := strings.Fields(line)
		switch {
		case len(f) >= 2 && strings.HasPrefix(f[0], "@"):
			job.Schedule, job.Command = f[0], strings.Join(f[1:], " ")
		case len(f) >= 6 && minuteField(f[0]) && cronField(f[1]) && cronField(f[2]) && cronField(f[3]) && cronField(f[4]):
			job.Schedule, job.Command = strings.Join(f[:5], " "), strings.Join(f[5:], " ")
		default:
			continue
		}
		jobs = append(jobs, job)
	}
	return jobs
}

// minuteField is a crontab's first field: digits, *, /, , and -, never
// a name.
func minuteField(s string) bool {
	return s != "" && strings.Trim(s, "0123456789*/,-") == ""
}

func cronField(s string) bool {
	return strings.Trim(s, "0123456789*/,-abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ") == "" && s != ""
}

// Timers lists systemd's timers.
func (s Schedules) Timers(ctx context.Context) ([]Timer, error) {
	switch s.OS {
	case "darwin":
		return nil, nil // launchd's services say themselves when they run
	case "windows":
		return s.timersWindows(ctx)
	}
	out, err := run(ctx, s.Exec, "sh -c "+Quote("systemctl list-timers --all --no-pager --no-legend --output=json 2>/dev/null || true"))
	if err != nil {
		return nil, err
	}
	return parseTimers(out), nil
}
