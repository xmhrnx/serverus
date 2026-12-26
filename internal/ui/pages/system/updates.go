package system

import (
	"context"
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/ops"
	"github.com/xmhrnx/serverus/internal/ui/async"
	"github.com/xmhrnx/serverus/internal/ui/env"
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

func (u *updates) tool() (ops.Updates, bool) {
	ex, ok := u.p.exec()
	return ops.Updates{Exec: ex, OS: u.p.session.OS()}, ok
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
		Message: "The packages are upgraded with " + pending.Manager + ". Services using them may restart; a few updates (the kernel or the system) need the server restarted to take effect.",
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
