package system

import (
	"context"
	"errors"
	"fmt"

	"gioui.org/layout"
	"github.com/xmhrnx/giode"

	"github.com/xmhrnx/serverus/internal/ops"
	"github.com/xmhrnx/serverus/internal/ui/async"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/theme"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// updates lists the package updates and installs them.
type updates struct {
	p        *Page
	data     *async.Resource[ops.Pending]
	refresh  *giode.ButtonElement
	all      *giode.ButtonElement
	list     *giode.VirtualListElement
	upgrades *giode.KeyedCache[string, *widgets.ToolButton]
	shown    []ops.Update
}

func newUpdates(p *Page) *updates {
	u := &updates{p: p, data: async.NewResource[ops.Pending](p.env.Invalidate)}
	u.refresh = widgets.Button(widgets.Secondary, "Check for updates", "refresh-cw").OnClick(u.check)
	u.all = widgets.Button(widgets.Primary, "Install all", "download").OnClick(u.installAll)
	u.upgrades = giode.NewKeyedCache[string, *widgets.ToolButton]()
	u.list = giode.VirtualList(func() int { return len(u.shown) }, 48, u.row,
		giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, Width: 6}}).ClickFocusesRow(false)
	return u
}

func (u *updates) tool() (ops.Updates, bool) {
	ex, ok := u.p.exec()
	return ops.Updates{Exec: ex}, ok
}

func (u *updates) load() {
	t, ok := u.tool()
	if ok {
		u.data.Reload(func(ctx context.Context) (ops.Pending, error) { return t.Check(ctx) })
	}
}

// check downloads fresh package lists, then lists the updates.
func (u *updates) check() {
	t, ok := u.tool()
	if !ok {
		return
	}
	u.p.act("Check for updates", "", "", t.Refresh, u.load)
}

func (u *updates) installAll() {
	pending, _ := u.data.Get()
	u.p.env.Confirm(env.Confirmation{
		Title:   fmt.Sprintf("Install %d updates?", len(pending.Updates)),
		Message: "The packages are upgraded with " + pending.Manager + " as root. Services using them may restart; a few updates (the kernel) need the server restarted to take effect.",
		Action:  "Install", OnConfirm: func() { u.install() },
	})
}

// install upgrades names, or everything, showing the package manager's
// output as it finishes.
func (u *updates) install(names ...string) {
	t, ok := u.tool()
	if !ok {
		return
	}
	what := "every package"
	if len(names) == 1 {
		what = names[0]
	}
	server := u.p.session.Server().Name
	u.p.output.Show("download", "Installing updates", server+"  ·  "+what, func(ctx context.Context) (string, error) {
		out, err := t.Upgrade(ctx, names...)
		u.p.env.Record(server, "Install updates", what, err)
		u.p.env.App.Post(u.load)
		if err != nil {
			return out, err
		}
		return out + "\n\nDone.", nil
	})
}

func (u *updates) row(i int) giode.Element {
	if i >= len(u.shown) {
		return giode.Box(giode.Styles{})
	}
	up := u.shown[i]
	btn := u.upgrades.Get(up.Name, func() *widgets.ToolButton {
		name := up.Name
		return widgets.NewToolButton("download", "Install this update", func() { u.install(name) })
	})
	version := up.To
	if up.From != "" {
		version = up.From + "  →  " + up.To
	}
	name := []giode.Element{giode.Text(up.Name, giode.Styles{Color: theme.Text, FontSize: theme.TextSm, FontWeight: giode.FontWeightMedium, FontFamily: theme.Mono})}
	if up.Security {
		name = append(name, widgets.Pill("Security", theme.Danger))
	}
	return giode.Row(giode.Styles{Width: -1, Gap: theme.Space3, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap, Padding: giode.SymmetricInset(theme.Space3, 4)},
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 2},
			giode.Row(giode.Styles{Gap: theme.Space2, Align: giode.AlignCenter}, name...),
			giode.Text(version, theme.Caption.With(giode.Styles{FontFamily: theme.Mono, FontSize: theme.TextXS, MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis})),
		),
		btn,
	)
}

func (u *updates) Layout(gtx layout.Context) layout.Dimensions {
	if _, ok := u.data.Get(); !ok && !u.data.Loading() && u.data.Err() == nil {
		u.load()
	}
	pending, ok := u.data.Get()
	// Security updates first.
	u.shown = u.shown[:0]
	for _, pass := range []bool{true, false} {
		for _, up := range pending.Updates {
			if up.Security == pass {
				u.shown = append(u.shown, up)
			}
		}
	}
	var body giode.Element = u.list
	switch {
	case !ok && errors.Is(u.data.Err(), ops.ErrNoPackageManager):
		body = widgets.EmptyState("package", "No package manager found", u.data.Err().Error())
	case !ok && u.data.Err() != nil:
		body = widgets.EmptyState("circle-alert", "Couldn't list the updates", u.data.Err().Error(), u.refresh)
	case !ok:
		body = widgets.Loading("Looking for updates…")
	case len(pending.Updates) == 0:
		body = widgets.EmptyState("circle-check", "Up to date", "Every package is at its newest version, as far as the package lists know. Check for updates to download fresh ones.", u.refresh)
	}
	summary := []giode.Element{}
	if ok {
		summary = append(summary, widgets.Pill(pending.Manager, theme.Muted), widgets.Pill(fmt.Sprintf("%d updates", len(pending.Updates)), theme.Primary))
		if n := pending.Security(); n > 0 {
			summary = append(summary, widgets.Pill(fmt.Sprintf("%d security", n), theme.Danger))
		}
		if pending.RebootPending {
			summary = append(summary, widgets.Pill("Restart needed", theme.Warning))
		}
	}
	actions := []giode.Element{u.refresh}
	if len(pending.Updates) > 0 {
		actions = append(actions, u.all)
	}
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Gap: theme.Space3},
		giode.Row(giode.Styles{Width: -1, Gap: theme.Space2, Align: giode.AlignCenter},
			giode.Row(giode.Styles{FlexGrow: 1, Gap: theme.Space2, Align: giode.AlignCenter}, summary...),
			giode.Row(giode.Styles{Gap: theme.Space2, Align: giode.AlignCenter}, actions...)),
		widgets.FlushCard(giode.Styles{Width: -1, FlexGrow: 1, Height: -1, Padding: giode.UniformInset(6)}, body),
	).Layout(gtx)
}
