package system

import (
	"context"
	"strings"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/ops"
	"github.com/xmhrnx/serverus/internal/ui/async"
	"github.com/xmhrnx/serverus/internal/ui/env"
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

func (f *firewall) tool() (ops.Firewall, bool) {
	ex, ok := f.p.exec()
	return ops.Firewall{Exec: ex, OS: f.p.session.OS()}, ok
}

// load reads the firewall; both of Linux's tools need root, so it may ask
// for the sudo password, which is why it waits for a click there.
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
		ctx, cancel := formContext()
		defer cancel()
		err := t.Allow(ctx, port, from, deny)
		action := "Allow in firewall"
		if deny {
			action = "Deny in firewall"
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
