package shell

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/system/biometric"

	"github.com/xmhrnx/serverus/internal/ui/dialogs"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/pages/activity"
	"github.com/xmhrnx/serverus/internal/ui/pages/fleet"
	"github.com/xmhrnx/serverus/internal/ui/pages/settings"
	"github.com/xmhrnx/serverus/internal/ui/scenes"
	"github.com/xmhrnx/serverus/internal/ui/theme"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// NewRoot builds the window's content.
func NewRoot(e *env.Env, cfg Config) *Root {
	r := &Root{env: e, views: map[string]*ServerView{}, prompts: cfg.Prompts, tray: cfg.Tray}
	r.confirm = dialogs.NewConfirm(e)
	r.scenes = scenes.NewOverlay(e.Scenes)
	r.lock = newLockScreen(r)
	r.locked = e.Repo.Settings().AppLock && biometric.Available() != biometric.None
	e.SetConfirmer(r.confirm.Show)
	r.editor = dialogs.NewServerDialog(e, cfg.Creds, cfg.Dialers, r.saved)
	r.sidebar = NewSidebar(e, SidebarActions{
		Select:     r.selectServer,
		Add:        r.editor.Add,
		Edit:       r.editor.Edit,
		Duplicate:  r.editor.Duplicate,
		Delete:     r.confirmDelete,
		Settings:   func() { r.goTo(placeSettings) },
		IsSelected: func(id string) bool { return r.place == placeServer && r.selected == id },
		Overview:   r.showOverview,
		OnOverview: func() bool { return r.place == placeFleet },
		Activity:   func() { r.goTo(placeActivity) },
		OnActivity: func() bool { return r.place == placeActivity },
	})
	r.welcome = NewWelcome(r.editor.Add)
	r.settings = settings.New(e, cfg.DataDir, r.applySettings)
	r.fleet = fleet.New(e, r.selectServer)
	r.activity = activity.New(e)
	r.transfers = NewTransfersPanel(e)
	r.drawer = giode.Drawer(&r.drawerOn, giode.SideRight, 380, func() giode.Element { return r.transfers },
		giode.Styles{Background: theme.Surface})
	r.nav = giode.Drawer(&r.navOn, giode.SideLeft, theme.SidebarWidth, func() giode.Element { return r.sidebar })
	r.navBtn = widgets.NewToolButton("list", "Servers", func() { r.navOn = !r.navOn })
	r.transBtn = widgets.NewToolButton("arrow-up-down", "Transfers", func() { r.drawerOn = !r.drawerOn })
	r.themeBtn = widgets.NewToolButton("sun", "Switch theme", r.toggleTheme)
	r.sidebar.SetTools(
		widgets.NewToolButton("arrow-up-down", "Transfers", func() { r.drawerOn = !r.drawerOn }),
		widgets.NewToolButton("sun", "Switch theme", r.toggleTheme),
		widgets.NewToolButton("lock", "Lock Serverus", r.Lock),
	)
	if servers := e.Repo.Servers(); len(servers) > 0 {
		r.selectServer(servers[0])
		if len(servers) > 1 {
			r.place = placeFleet // one server opens straight to it
		}
	}
	return r
}
