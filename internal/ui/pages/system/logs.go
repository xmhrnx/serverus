package system

import (
	"context"
	"errors"
	"strings"
	"time"

	"gioui.org/layout"
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/dropdown"
	"github.com/xmhrnx/giode/ui/components/input"

	"github.com/xmhrnx/serverus/internal/ops"
	"github.com/xmhrnx/serverus/internal/ui/async"
	"github.com/xmhrnx/serverus/internal/ui/theme"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

var (
	priorities = []struct {
		label string
		max   int
	}{{"Everything", -1}, {"Errors and worse", 3}, {"Warnings and worse", 4}, {"Notices and worse", 5}, {"Info and worse", 6}}
	periods = []struct{ label, since string }{
		{"Last 15 minutes", "15 minutes ago"}, {"Last hour", "1 hour ago"}, {"Today", "today"},
		{"Last 24 hours", "24 hours ago"}, {"Last 7 days", "7 days ago"}, {"Any time", ""},
	}
)

// followEvery is how often a followed log is read again.
const followEvery = 5 * time.Second

// logs searches the system journal.
type logs struct {
	p        *Page
	data     *async.Resource[[]ops.LogEntry]
	priority *dropdown.Select
	period   *dropdown.Select
	unit     *input.Input
	grep     *widgets.SearchField
	follow   *widgets.ToolButton
	refresh  *widgets.ToolButton
	list     *giode.VirtualListElement
	entries  []ops.LogEntry
	query    ops.LogQuery
	live     bool
}

func newLogs(p *Page) *logs {
	l := &logs{p: p, data: async.NewResource[[]ops.LogEntry](p.env.Invalidate)}
	sel := giode.Styles{Width: 190, Background: theme.Sunken, Color: theme.Text, BorderColor: theme.Border, BorderRadius: theme.RadiusMd}
	labels := func(n int, at func(int) string) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = at(i)
		}
		return out
	}
	l.priority = giode.Input.Select(sel, labels(len(priorities), func(i int) string { return priorities[i].label })...).OnChange(func(int) { l.load() })
	l.period = giode.Input.Select(sel, labels(len(periods), func(i int) string { return periods[i].label })...).OnChange(func(int) { l.load() })
	l.period.SetSelected(1)
	l.unit = widgets.CodeField("Any service (nginx.service)").Submit(func(string) { l.load() })
	l.grep = widgets.NewSearchField("Search the messages", nil)
	l.follow = widgets.NewToolButton("play", "Follow: read new messages every few seconds", func() { l.live = !l.live })
	l.refresh = widgets.NewToolButton("refresh-cw", "Search", l.load)
	l.list = giode.VirtualList(func() int { return len(l.entries) }, 40, l.row,
		giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, Width: 6}}).ClickFocusesRow(false)
	return l
}

func (l *logs) load() {
	ex, ok := l.p.exec()
	if !ok {
		return
	}
	q := ops.LogQuery{
		Lines: 500, Priority: priorities[l.priority.Selected()].max, Since: periods[l.period.Selected()].since,
		Unit: strings.TrimSpace(l.unit.Text()), Grep: strings.TrimSpace(l.grep.Text()),
	}
	l.query = q
	l.data.Reload(func(ctx context.Context) ([]ops.LogEntry, error) { return ops.Journal{Exec: ex}.Read(ctx, q) })
}

func (l *logs) row(i int) giode.Element {
	if i >= len(l.entries) {
		return giode.Box(giode.Styles{})
	}
	// Newest first.
	e := l.entries[len(l.entries)-1-i]
	c := theme.Muted
	switch {
	case e.Priority <= 3:
		c = theme.Danger
	case e.Priority == 4:
		c = theme.Warning
	case e.Priority == 5:
		c = theme.Info
	}
	source := e.Source
	if e.Unit != "" && !strings.HasPrefix(e.Unit, source) {
		source += " · " + e.Unit
	}
	return giode.Row(giode.Styles{Width: -1, Gap: theme.Space3, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap, Padding: giode.SymmetricInset(theme.Space2, 3)},
		giode.Box(giode.Styles{Width: 4, Height: 28, BorderRadius: 2, Background: c}),
		giode.Stack(giode.Styles{Width: 96, Gap: 1},
			giode.Text(e.Time.Format("15:04:05"), giode.Styles{Color: theme.Text, FontSize: theme.TextXS, FontFamily: theme.Mono}),
			giode.Text(e.Time.Format("2 Jan"), theme.Caption.With(giode.Styles{FontSize: theme.TextXS})),
		),
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 1},
			giode.Text(e.Message, giode.Styles{Color: theme.Text, FontSize: theme.TextSm, FontFamily: theme.Mono, MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis}),
			giode.Text(source+"  ·  "+ops.PriorityName(e.Priority), theme.Caption.With(giode.Styles{FontSize: theme.TextXS, MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis})),
		),
	)
}

func (l *logs) Layout(gtx layout.Context) layout.Dimensions {
	if _, ok := l.data.Get(); !ok && !l.data.Loading() && l.data.Err() == nil {
		l.load()
	}
	if l.live && !l.data.Loading() && time.Since(l.data.LoadedAt()) > followEvery {
		l.load()
	}
	if l.live {
		l.follow.SetIcon("circle-stop")
		l.follow.Tint(theme.Primary)
	} else {
		l.follow.SetIcon("play")
		l.follow.Tint(theme.Muted)
	}
	l.entries, _ = l.data.Get()
	var body giode.Element = l.list
	err := l.data.Err()
	switch {
	case errors.Is(err, ops.ErrNoSystemd):
		body = widgets.EmptyState("scroll-text", "No systemd journal", "This server keeps its logs some other way. Look in /var/log in Files.")
	case err != nil && len(l.entries) == 0:
		body = widgets.EmptyState("circle-alert", "Couldn't read the journal", err.Error())
	case !l.data.LoadedAt().IsZero() && len(l.entries) == 0:
		body = widgets.EmptyState("search", "No messages", "Nothing matches. Try a longer period or fewer filters.")
	case len(l.entries) == 0:
		body = widgets.Loading("Reading the journal…")
	}
	var filters giode.Element
	if giode.Compact() {
		filters = giode.Stack(giode.Styles{Width: -1, Gap: theme.Space2},
			giode.Row(giode.Styles{Width: -1, Gap: theme.Space2, Wrap: giode.WrapNoWrap}, giode.Box(giode.Styles{FlexGrow: 1}, l.grep), l.refresh, l.follow),
			giode.Row(giode.Styles{Width: -1, Gap: theme.Space2}, l.priority, l.period, giode.Box(giode.Styles{Width: -1}, l.unit)))
	} else {
		filters = giode.Row(giode.Styles{Width: -1, Gap: theme.Space2, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1, Width: -1}, l.grep), giode.Box(giode.Styles{Width: 200}, l.unit), l.priority, l.period, l.refresh, l.follow)
	}
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Gap: theme.Space3},
		filters,
		widgets.FlushCard(giode.Styles{Width: -1, FlexGrow: 1, Height: -1, Padding: giode.UniformInset(6)}, body),
	).Layout(gtx)
}
