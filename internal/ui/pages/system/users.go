package system

import (
	"context"
	"fmt"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/menu"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"github.com/xmhrnx/serverus/internal/ops"
	"github.com/xmhrnx/serverus/internal/ui/async"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

type loginKey struct{ user, terminal string }

// users shows the accounts, who's signed in and recent sign-ins, and
// manages accounts.
type users struct {
	p       *Page
	data    *async.Resource[ops.AccountsInfo]
	add     *giode.ButtonElement
	refresh *widgets.ToolButton
	system  *widgets.ToolButton
	all     bool // system accounts too
	menu    *menu.Menu
	target  ops.Account
	signOut *giode.KeyedCache[loginKey, *giode.ButtonElement]
	rows    *giode.KeyedCache[string, *giode.PressableElement]
	current map[string]ops.Account
	scroll  *scroll.Scroll
}

func (u *users) tool() (ops.Accounts, bool) {
	ex, ok := u.p.exec()
	return ops.Accounts{Exec: ex, OS: u.p.session.OS()}, ok
}

func (u *users) load() {
	t, ok := u.tool()
	if ok {
		u.data.Reload(t.List)
	}
}

func (u *users) adminGroup() string {
	info, _ := u.data.Get()
	if info.AdminGroup == "" {
		return "sudo"
	}
	return info.AdminGroup
}

func (u *users) askAdd() {
	t, ok := u.tool()
	if !ok {
		return
	}
	group := u.adminGroup()
	server := u.p.session.Server().Name
	u.p.userForm.Show("user-plus", "Add a user", server, func(v []string, admin bool) error {
		name := strings.TrimSpace(v[0])
		ctx, cancel := formContext()
		defer cancel()
		err := t.Add(ctx, name, v[1], admin, group)
		u.p.env.Record(server, "Add user", name, err)
		if err == nil {
			u.p.env.App.Post(u.load)
		}
		return err
	})
}

func (u *users) askPassword(a ops.Account) {
	t, ok := u.tool()
	if !ok {
		return
	}
	server := u.p.session.Server().Name
	u.p.form.Show("key-round", "Set "+a.Name+"'s password", server, func(v []string, _ bool) error {
		if len(v[0]) < 8 {
			return fmt.Errorf("use at least 8 characters")
		}
		ctx, cancel := formContext()
		defer cancel()
		err := t.SetPassword(ctx, a.Name, v[0])
		u.p.env.Record(server, "Set password", a.Name, err)
		return err
	})
}

func (u *users) setAdmin(a ops.Account) {
	t, ok := u.tool()
	if !ok {
		return
	}
	group := u.adminGroup()
	action := "Make administrator"
	if a.Admin {
		action = "Remove administrator rights"
	}
	u.p.act(action, a.Name, a.Name+": done", func(ctx context.Context) error { return t.SetAdmin(ctx, a.Name, !a.Admin, group) }, u.load)
}

func (u *users) setLocked(a ops.Account) {
	t, ok := u.tool()
	if !ok {
		return
	}
	action := "Lock user"
	if a.Locked {
		action = "Unlock user"
	}
	u.p.act(action, a.Name, a.Name+": done", func(ctx context.Context) error { return t.SetLocked(ctx, a.Name, !a.Locked) }, u.load)
}

func (u *users) remove(a ops.Account) {
	t, ok := u.tool()
	if !ok {
		return
	}
	u.p.env.Confirm(env.Confirmation{
		Title: "Delete " + a.Name + "?", Message: "The account and its home folder " + a.Home + " are deleted from the server. This can't be undone.",
		Action: "Delete", Destructive: true,
		OnConfirm: func() {
			u.p.act("Delete user", a.Name, a.Name+" is deleted", func(ctx context.Context) error { return t.Remove(ctx, a.Name) }, u.load)
		},
	})
}

func (u *users) endSession(l ops.Login) {
	t, ok := u.tool()
	if !ok {
		return
	}
	u.p.env.Confirm(env.Confirmation{
		Title: "Sign out " + l.User + "?", Message: "Everything running on " + l.Terminal + " is stopped at once. If that's your own connection, Serverus is signed out too.",
		Action: "Sign out", Destructive: true,
		OnConfirm: func() {
			u.p.act("End session", l.User+" on "+l.Terminal, l.User+" is signed out", func(ctx context.Context) error { return t.EndSession(ctx, l.Terminal) }, u.load)
		},
	})
}
