package system

import (
	"context"
	"strings"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dropdown"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"github.com/xmhrnx/serverus/internal/ops"
	"github.com/xmhrnx/serverus/internal/ui/async"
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

// logs searches the system log.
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
	l.data.Reload(func(ctx context.Context) ([]ops.LogEntry, error) {
		return ops.Journal{Exec: ex, OS: l.p.session.OS()}.Read(ctx, q)
	})
}

// unitHint says what the service filter takes on this system.
func (l *logs) unitHint() string {
	switch l.p.session.OS() {
	case "darwin":
		return "Any process or subsystem"
	case "windows":
		return "Any source (Application Error)"
	}
	return "Any service (nginx.service)"
}
