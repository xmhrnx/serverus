package system

import (
	"context"
	"errors"
	"strings"

	"gioui.org/layout"
	"github.com/xmhrnx/giode"

	"github.com/xmhrnx/serverus/internal/ops"
	"github.com/xmhrnx/serverus/internal/ui/async"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/theme"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// firewall shows and edits the ufw or firewalld rules.
type firewall struct {
	p       *Page
	data    *async.Resource[ops.FirewallStatus]
	add     *giode.ButtonElement
	toggle  *giode.ButtonElement
	load2   *giode.ButtonElement
	refresh *widgets.ToolButton
	deletes *giode.KeyedCache[string, *widgets.ToolButton]
	list    *giode.VirtualListElement
	rules   []ops.FirewallRule
}

func newFirewall(p *Page) *firewall {
	f := &firewall{p: p, data: async.NewResource[ops.FirewallStatus](p.env.Invalidate)}
	f.add = widgets.Button(widgets.Primary, "Add rule", "plus").OnClick(f.askRule)
	f.toggle = widgets.Button(widgets.Secondary, "Turn on", "shield").OnClick(f.flip)
	f.load2 = widgets.Button(widgets.Primary, "Read the firewall", "shield").OnClick(f.load)
	f.refresh = widgets.NewToolButton("refresh-cw", "Refresh", f.load)
	f.deletes = giode.NewKeyedCache[string, *widgets.ToolButton]()
	f.list = giode.VirtualList(func() int { return len(f.rules) }, 44, f.row,
		giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, Width: 6}}).ClickFocusesRow(false)
	return f
}

func (f *firewall) tool() (ops.Firewall, bool) {
	ex, ok := f.p.exec()
	return ops.Firewall{Exec: ex}, ok
}

// load reads the firewall; both tools need root, so it may ask for the
// sudo password, which is why it waits for a click the first time.
func (f *firewall) load() {
	t, ok := f.tool()
	if ok {
		f.data.Reload(t.Status)
	}
}

func (f *firewall) flip() {
	t, ok := f.tool()
	if !ok {
		return
	}
	st, _ := f.data.Get()
	if st.Active {
		f.p.env.Confirm(env.Confirmation{
			Title: "Turn the firewall off?", Message: "Every port the server listens on becomes reachable from the network.",
			Action: "Turn off", Destructive: true,
			OnConfirm: func() {
				f.p.act("Firewall off", st.Tool, "The firewall is off", func(ctx context.Context) error { return t.SetActive(ctx, false) }, f.load)
			},
		})
		return
	}
	f.p.act("Firewall on", st.Tool, "The firewall is on; SSH stays allowed", func(ctx context.Context) error { return t.SetActive(ctx, true) }, f.load)
}

func (f *firewall) askRule() {
	t, ok := f.tool()
	if !ok {
		return
	}
	server := f.p.session.Server().Name
	f.p.ruleForm.Show("shield", "Add a firewall rule", server, func(v []string, deny bool) error {
		port, from := strings.TrimSpace(v[0]), strings.TrimSpace(v[1])
		err := t.Allow(context.Background(), port, from, deny)
		action := "Allow port"
		if deny {
			action = "Deny port"
		}
		detail := port
		if from != "" {
			detail += " from " + from
		}
		f.p.env.Record(server, action, detail, err)
		if err == nil {
			f.p.env.App.Post(f.load)
		}
		return err
	})
}

func (f *firewall) remove(r ops.FirewallRule) {
	t, ok := f.tool()
	if !ok {
		return
	}
	f.p.env.Confirm(env.Confirmation{
		Title: "Delete the rule for " + r.To + "?", Message: r.Action + " " + r.To + " from " + r.From + " is removed.",
		Action: "Delete", Destructive: true,
		OnConfirm: func() {
			f.p.act("Delete firewall rule", r.Action+" "+r.To+" from "+r.From, "The rule is deleted", func(ctx context.Context) error { return t.Delete(ctx, r) }, f.load)
		},
	})
}

func (f *firewall) row(i int) giode.Element {
	if i >= len(f.rules) {
		return giode.Box(giode.Styles{})
	}
	r := f.rules[i]
	del := f.deletes.Get(r.ID, func() *widgets.ToolButton {
		id := r.ID
		return widgets.NewToolButton("trash-2", "Delete the rule", func() {
			for _, x := range f.rules {
				if x.ID == id {
					f.remove(x)
				}
			}
		}).Tint(theme.Danger)
	})
	c := theme.Success
	if r.Action != "ALLOW" {
		c = theme.Danger
	}
	to := r.To
	if r.V6 {
		to += " (IPv6)"
	}
	return giode.Row(giode.Styles{Width: -1, Gap: theme.Space3, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap, Padding: giode.SymmetricInset(theme.Space3, 4)},
		widgets.Pill(r.Action, c),
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 2},
			giode.Text(to, giode.Styles{Color: theme.Text, FontSize: theme.TextSm, FontWeight: giode.FontWeightMedium, FontFamily: theme.Mono}),
			giode.Text("from "+r.From, theme.Caption)),
		del)
}

func (f *firewall) Layout(gtx layout.Context) layout.Dimensions {
	st, ok := f.data.Get()
	f.rules = st.Rules
	err := f.data.Err()
	var body giode.Element = f.list
	switch {
	case errors.Is(err, ops.ErrNoFirewall):
		body = widgets.EmptyState("shield", "No firewall tool", err.Error())
	case !ok && err != nil:
		body = widgets.EmptyState("circle-alert", "Couldn't read the firewall", err.Error(), f.load2)
	case !ok && f.data.Loading():
		body = widgets.Loading("Reading the firewall…")
	case !ok:
		body = widgets.EmptyState("shield", "Firewall", "Reading the rules needs root; Serverus asks for the sudo password if sudo wants one.", f.load2)
	case len(st.Rules) == 0:
		body = widgets.EmptyState("shield", "No rules", "Add a rule to allow or deny a port.", f.add)
	}
	head := []giode.Element{}
	if ok {
		state, c := "Off", theme.Warning
		f.toggle.Label("Turn on")
		if st.Active {
			state, c = "On", theme.Success
			f.toggle.Label("Turn off")
		}
		head = append(head, widgets.Pill(st.Tool, theme.Muted), widgets.Pill(state, c))
		if st.Default != "" {
			head = append(head, giode.Text("Default: "+st.Default, theme.Caption.With(giode.Styles{MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis})))
		}
	}
	actions := []giode.Element{f.refresh}
	if ok {
		actions = append(actions, f.toggle, f.add)
	}
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Gap: theme.Space3},
		giode.Row(giode.Styles{Width: -1, Gap: theme.Space2, Align: giode.AlignCenter},
			giode.Row(giode.Styles{FlexGrow: 1, Gap: theme.Space2, Align: giode.AlignCenter}, head...),
			giode.Row(giode.Styles{Gap: theme.Space2, Align: giode.AlignCenter}, actions...)),
		widgets.FlushCard(giode.Styles{Width: -1, FlexGrow: 1, Height: -1, Padding: giode.UniformInset(6)}, body),
	).Layout(gtx)
}
