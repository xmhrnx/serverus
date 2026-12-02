package system

import (
	"context"
	"fmt"
	"strings"

	"gioui.org/layout"
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/menu"
	"github.com/xmhrnx/giode/ui/components/scroll"

	"github.com/xmhrnx/serverus/internal/ops"
	"github.com/xmhrnx/serverus/internal/ui/async"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/theme"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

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
	menus   *giode.KeyedCache[string, *widgets.ToolButton]
	signOut *giode.KeyedCache[string, *giode.ButtonElement]
	rows    *giode.KeyedCache[string, *giode.PressableElement]
	current map[string]ops.Account
	scroll  *scroll.Scroll
}

func newUsers(p *Page) *users {
	u := &users{p: p, data: async.NewResource[ops.AccountsInfo](p.env.Invalidate)}
	u.add = widgets.Button(widgets.Primary, "Add user", "user-plus").OnClick(u.askAdd)
	u.refresh = widgets.NewToolButton("refresh-cw", "Refresh", u.load)
	u.system = widgets.NewToolButton("eye-off", "Show system accounts", func() { u.all = !u.all })
	u.menus = giode.NewKeyedCache[string, *widgets.ToolButton]()
	u.signOut = giode.NewKeyedCache[string, *giode.ButtonElement]()
	u.rows = giode.NewKeyedCache[string, *giode.PressableElement]()
	u.current = map[string]ops.Account{}
	u.scroll = giode.Scroll(u.content, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, Width: 6}})
	return u
}

func (u *users) tool() (ops.Accounts, bool) {
	ex, ok := u.p.exec()
	return ops.Accounts{Exec: ex}, ok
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
		err := t.Add(context.Background(), name, v[1], admin, group)
		u.p.env.Record(server, "Add user", name, err)
		if err == nil {
			u.p.env.App.Post(u.load)
		}
		return err
	})
}

// openMenu shows the actions for a.
func (u *users) openMenu(a ops.Account, e giode.ClickEvent) {
	u.target = a
	admin := "Make administrator"
	if a.Admin {
		admin = "Remove administrator rights"
	}
	lock := "Lock the password"
	if a.Locked {
		lock = "Unlock the password"
	}
	u.menu = giode.Menu(giode.Styles{Background: theme.Surface, Color: theme.Text, BorderRadius: theme.RadiusMd}).
		IconItem(theme.IconSource("key-round"), "Set the password…", func() { u.askPassword(u.target) }).
		IconItem(theme.IconSource("shield"), admin, func() { u.setAdmin(u.target) }).
		IconItem(theme.IconSource("lock"), lock, func() { u.setLocked(u.target) }).
		Separator().
		IconItem(theme.IconSource("trash-2"), "Delete the user…", func() { u.remove(u.target) })
	u.menu.OpenAtClick(e)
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
		err := t.SetPassword(context.Background(), a.Name, v[0])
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

// accountRow is a's row; a click opens its actions.
func (u *users) accountRow(a ops.Account) giode.Element {
	u.current[a.Name] = a
	name := a.Name
	return u.rows.Get(name, func() *giode.PressableElement {
		more := widgets.NewToolButton("ellipsis-vertical", "Actions", nil)
		open := func(e giode.ClickEvent) { u.openMenu(u.current[name], e) }
		return giode.Pressable(func(ps giode.PressState) giode.Element {
			a := u.current[name]
			pills := []giode.Element{giode.Text(a.Name, giode.Styles{Color: theme.Text, FontSize: theme.TextBase, FontWeight: giode.FontWeightMedium})}
			if a.UID == 0 {
				pills = append(pills, widgets.Pill("root", theme.Danger))
			} else if a.Admin {
				pills = append(pills, widgets.Pill("Administrator", theme.Primary))
			}
			if a.Locked {
				pills = append(pills, widgets.Pill("Locked", theme.Warning))
			}
			detail := fmt.Sprintf("uid %d  ·  %s  ·  %s", a.UID, a.Home, a.Shell)
			if len(a.Groups) > 0 {
				detail += "  ·  " + strings.Join(a.Groups, ", ")
			}
			bg := giode.Color("transparent")
			if ps.Hovered {
				bg = theme.HoverFill
			}
			return giode.Row(giode.Styles{Width: -1, Gap: theme.Space3, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap, Padding: giode.SymmetricInset(6, 6), BorderRadius: theme.RadiusMd, Background: bg},
				theme.Icon("user-round", 18, theme.Muted),
				giode.Stack(giode.Styles{FlexGrow: 1, Gap: 2},
					giode.Row(giode.Styles{Gap: theme.Space2, Align: giode.AlignCenter}, pills...),
					giode.Text(detail, theme.Caption.With(giode.Styles{MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis, FontSize: theme.TextXS}))),
				more)
		}).Label(name).OnClick(open).OnSecondaryClick(open).OnLongPress(open)
	})
}

func (u *users) content() giode.Element {
	info, ok := u.data.Get()
	if !ok {
		if err := u.data.Err(); err != nil {
			return widgets.EmptyState("circle-alert", "Couldn't read the users", err.Error())
		}
		return widgets.Loading("Reading the users…")
	}
	people := []giode.Element{widgets.CardHeader("users", theme.Primary, "Users", "Click one for its actions", u.system, u.refresh, u.add)}
	for _, a := range info.Accounts {
		if u.all || a.Person() {
			people = append(people, u.accountRow(a))
		}
	}
	online := []giode.Element{widgets.CardHeader("plug", theme.Success, "Signed in now", fmt.Sprintf("%d sessions", len(info.Online)))}
	for _, l := range info.Online {
		l := l
		btn := u.signOut.Get(l.User+l.Terminal, func() *giode.ButtonElement {
			return widgets.Button(widgets.Ghost, "Sign out", "unplug").OnClick(func() { u.endSession(l) })
		})
		from := l.From
		if from == "" {
			from = "this machine"
		}
		online = append(online, giode.Row(giode.Styles{Width: -1, Gap: theme.Space3, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			giode.Stack(giode.Styles{FlexGrow: 1, Gap: 2},
				giode.Text(l.User+"  ·  "+l.Terminal, giode.Styles{Color: theme.Text, FontSize: theme.TextSm, FontWeight: giode.FontWeightMedium}),
				giode.Text("since "+l.Since+" from "+from, theme.Caption)),
			btn))
	}
	recent := widgets.Card(giode.Styles{Width: -1, Gap: theme.Space2},
		widgets.CardHeader("history", theme.Info, "Recent sign-ins", "From last"),
		giode.Text(strings.Join(info.Recent, "\n"), giode.Styles{Color: theme.Muted, FontSize: theme.TextXS, FontFamily: theme.Mono, LineHeight: 17}))
	return giode.Stack(giode.Styles{Width: -1, Gap: theme.Space3, Padding: giode.Inset{Right: theme.Space2}},
		widgets.Card(giode.Styles{Width: -1, Gap: theme.Space2}, people...),
		widgets.Card(giode.Styles{Width: -1, Gap: theme.Space3}, online...),
		recent)
}

func (u *users) Layout(gtx layout.Context) layout.Dimensions {
	if _, ok := u.data.Get(); !ok && !u.data.Loading() && u.data.Err() == nil {
		u.load()
	}
	if u.all {
		u.system.SetIcon("eye")
		u.system.SetTooltip("Hide system accounts")
	} else {
		u.system.SetIcon("eye-off")
		u.system.SetTooltip("Show system accounts")
	}
	overlays := []giode.Element{}
	if u.menu != nil {
		overlays = append(overlays, u.menu)
	}
	return widgets.WithOverlays(u.scroll, overlays...).Layout(gtx)
}
