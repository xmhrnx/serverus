package system

import (
	"context"
	"errors"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"

	"github.com/xmhrnx/serverus/internal/ops"
	"github.com/xmhrnx/serverus/internal/ui/async"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// scheduled is what the schedule section shows.
type scheduled struct {
	crontab string
	noCron  bool
	timers  []ops.Timer
}

// schedule shows the crontab and systemd timers, and edits the crontab.
type schedule struct {
	p       *Page
	data    *async.Resource[scheduled]
	whose   *segmented.Control
	edit    *giode.ButtonElement
	refresh *widgets.ToolButton
	scroll  *scroll.Scroll
	asRoot  bool // what data was read for
}

const cronHint = "Each line: minute hour day-of-month month day-of-week command, like 30 2 * * 1 /usr/local/bin/backup.sh for 02:30 every Monday, or @reboot, @daily, @weekly. crontab checks the lines when it's saved."

func (s *schedule) tool() (ops.Schedules, bool) {
	ex, ok := s.p.exec()
	return ops.Schedules{Exec: ex, OS: s.p.session.OS()}, ok
}

func (s *schedule) load() {
	t, ok := s.tool()
	if !ok {
		return
	}
	root := s.whose.Selected() == 1
	s.asRoot = root
	s.data.Reload(func(ctx context.Context) (scheduled, error) {
		tab, err := t.Crontab(ctx, root)
		noCron := errors.Is(err, ops.ErrNoCron)
		if err != nil && !noCron {
			return scheduled{}, err
		}
		timers, err := t.Timers(ctx)
		if err != nil && noCron { // there's nothing else to show
			return scheduled{}, err
		}
		return scheduled{crontab: tab, noCron: noCron, timers: timers}, nil
	})
}

func (s *schedule) openEditor() {
	t, ok := s.tool()
	if !ok {
		return
	}
	cur, _ := s.data.Get()
	root := s.asRoot
	whose := "your crontab"
	if root {
		whose = "root's crontab"
	}
	server := s.p.session.Server().Name
	s.p.editor.Show("Edit "+whose, server, cronHint, cur.crontab, func(text string) error {
		ctx, cancel := formContext()
		defer cancel()
		err := t.SaveCrontab(ctx, root, text)
		s.p.env.Record(server, "Edit crontab", whose, err)
		if err == nil {
			s.p.env.App.Post(s.load)
		}
		return err
	})
}
