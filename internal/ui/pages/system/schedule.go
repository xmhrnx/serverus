package system

import (
	"context"
	"errors"
	"strings"

	"gioui.org/layout"
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/scroll"
	"github.com/xmhrnx/giode/ui/components/segmented"

	"github.com/xmhrnx/serverus/internal/ops"
	"github.com/xmhrnx/serverus/internal/ui/async"
	"github.com/xmhrnx/serverus/internal/ui/theme"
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

func newSchedule(p *Page) *schedule {
	s := &schedule{p: p, data: async.NewResource[scheduled](p.env.Invalidate)}
	s.whose = giode.Input.Segmented("My crontab", "root's crontab").Styles(giode.Styles{FontSize: theme.TextSm}).OnChange(func(int) { s.load() })
	s.edit = widgets.Button(widgets.Primary, "Edit crontab", "pencil").OnClick(s.openEditor)
	s.refresh = widgets.NewToolButton("refresh-cw", "Refresh", s.load)
	s.scroll = giode.Scroll(s.content, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, Width: 6}})
	return s
}

func (s *schedule) tool() (ops.Schedules, bool) {
	ex, ok := s.p.exec()
	return ops.Schedules{Exec: ex}, ok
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
		timers, _ := t.Timers(ctx)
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
		err := t.SaveCrontab(context.Background(), root, text)
		s.p.env.Record(server, "Edit crontab", whose, err)
		if err == nil {
			s.p.env.App.Post(s.load)
		}
		return err
	})
}

func (s *schedule) content() giode.Element {
	cur, ok := s.data.Get()
	if !ok {
		if err := s.data.Err(); err != nil {
			return widgets.EmptyState("circle-alert", "Couldn't read the crontab", err.Error())
		}
		return widgets.Loading("Reading the schedule…")
	}
	jobs := ops.ParseCrontab(cur.crontab)
	cron := []giode.Element{widgets.CardHeader("clock", theme.Primary, "Cron jobs", "", s.edit)}
	if cur.noCron {
		cron = []giode.Element{widgets.CardHeader("clock", theme.Primary, "Cron jobs", ""), giode.Text("cron isn't installed on this server; its systemd timers are below.", theme.Caption)}
	} else if len(jobs) == 0 {
		cron = append(cron, giode.Text("No jobs. Edit the crontab to add one.", theme.Caption))
	}
	for _, j := range jobs {
		c := theme.Text
		state := []giode.Element{giode.Text(j.Schedule, giode.Styles{Color: theme.Primary, FontSize: theme.TextSm, FontFamily: theme.Mono, FontWeight: giode.FontWeightSemiBold})}
		if j.Comment {
			c = theme.Faint
			state = append(state, widgets.Pill("Off", theme.Muted))
		}
		cron = append(cron, giode.Stack(giode.Styles{Width: -1, Gap: 2},
			giode.Row(giode.Styles{Gap: theme.Space2, Align: giode.AlignCenter}, state...),
			giode.Text(j.Command, giode.Styles{Color: c, FontSize: theme.TextSm, FontFamily: theme.Mono, MaxLines: 2, TextOverflow: giode.TextOverflowEllipsis})))
	}
	timers := []giode.Element{widgets.CardHeader("timer", theme.Info, "systemd timers", "Next and last runs")}
	if len(cur.timers) == 0 {
		timers = append(timers, giode.Text("No timers, or no systemd.", theme.Caption))
	}
	for _, t := range cur.timers {
		next := t.Next
		if next == "" {
			next = "not scheduled"
		}
		last := t.Last
		if last == "" {
			last = "never"
		}
		timers = append(timers, giode.Row(giode.Styles{Width: -1, Gap: theme.Space3, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			giode.Stack(giode.Styles{FlexGrow: 1, Gap: 2},
				giode.Text(strings.TrimSuffix(t.Unit, ".timer"), giode.Styles{Color: theme.Text, FontSize: theme.TextSm, FontWeight: giode.FontWeightMedium}),
				giode.Text("runs "+t.Activates, theme.Caption.With(giode.Styles{FontSize: theme.TextXS}))),
			giode.Stack(giode.Styles{Gap: 2},
				giode.Text("Next "+next, giode.Styles{Color: theme.Text, FontSize: theme.TextXS, FontFamily: theme.Mono}),
				giode.Text("Last "+last, theme.Caption.With(giode.Styles{FontSize: theme.TextXS, FontFamily: theme.Mono})))))
	}
	return giode.Stack(giode.Styles{Width: -1, Gap: theme.Space3, Padding: giode.Inset{Right: theme.Space2}},
		widgets.Card(giode.Styles{Width: -1, Gap: theme.Space3}, cron...),
		widgets.Card(giode.Styles{Width: -1, Gap: theme.Space3}, timers...))
}

func (s *schedule) Layout(gtx layout.Context) layout.Dimensions {
	if _, ok := s.data.Get(); !ok && !s.data.Loading() && s.data.Err() == nil {
		s.load()
	}
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Gap: theme.Space3},
		giode.Row(giode.Styles{Width: -1, Gap: theme.Space2, Align: giode.AlignCenter},
			giode.Box(giode.Styles{FlexGrow: 1}, s.whose), s.refresh),
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1, Height: -1}, s.scroll),
	).Layout(gtx)
}
