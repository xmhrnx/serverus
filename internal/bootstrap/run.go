package bootstrap

import (
	"fmt"
	"github.com/xmhrnx/serverus/internal/selfupdate"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/securestore"

	"github.com/xmhrnx/serverus/assets"
	"github.com/xmhrnx/serverus/internal/audit"
	"github.com/xmhrnx/serverus/internal/session"
	"github.com/xmhrnx/serverus/internal/storage"
	"github.com/xmhrnx/serverus/internal/transfer"
	"github.com/xmhrnx/serverus/internal/transport"
	"github.com/xmhrnx/serverus/internal/transport/connector"
	"github.com/xmhrnx/serverus/internal/transport/sshx"
	"github.com/xmhrnx/serverus/internal/tunnel"
	"github.com/xmhrnx/serverus/internal/ui/dialogs"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/scenes"
	"github.com/xmhrnx/serverus/internal/ui/theme"
	"github.com/xmhrnx/serverus/internal/ui/tray"
)

// Run starts the app and returns when its window closes.
func Run() error {
	dir, err := dataDir()
	if err != nil {
		return fmt.Errorf("data folder: %w", err)
	}
	if err := theme.LoadFonts(assets.Files); err != nil {
		return err
	}
	if err := theme.LoadIcons(assets.Files); err != nil {
		return err
	}
	if err := theme.LoadLogo(assets.Icon); err != nil {
		return err
	}
	repo, err := storage.OpenRepository(dir)
	if err != nil {
		return err
	}
	settings := repo.Settings()
	theme.Install(settings.Tint, settings.Accent)
	theme.Apply(settings.Theme)
	securestore.Service = AppID

	e := &env.Env{
		Repo:    repo,
		Secrets: storage.Secrets{Store: secureStore{}},
		Toasts:  newToaster(),
	}
	e.Activity = audit.Open(dir)
	e.DataDir = dir
	if err := scenes.Load(assets.Files); err != nil {
		return err
	}
	e.Scenes = scenes.NewDirector(func() bool { return repo.Settings().MuggleMode }, func() {
		if e.App != nil {
			e.App.Invalidate()
		}
	})
	var w window
	e.App = w.newApp(e)

	prompts := newPrompts(e.App)
	creds := &dialogs.Credentials{Secrets: e.Secrets, Prompt: prompts.Secret}
	knownHosts := storage.OpenKnownHosts(dir)
	dialerWith := func(c transport.Credentials) transport.Dialer {
		return connector.New(sshx.Options{
			Credentials:  c,
			HostKeys:     knownHosts,
			Prompt:       prompts.HostKey,
			LookupServer: repo.Server,
			KeepAlive:    30 * time.Second,
		})
	}
	e.Tunnels = tunnel.NewManager(e.App.Invalidate)
	e.Transfers = transfer.NewQueue(settings.MaxTransfers, e.App.Invalidate)
	var trayIcon *tray.Tray
	e.Sessions = session.NewManager(dialerWith(creds), func() {
		e.App.Invalidate()
		trayIcon.Sync()
	}, e.MetricsInterval, sessionHooks(e, prompts.Secret))
	trayIcon = tray.Install(e, assets.TrayIcon, assets.TrayTemplate)

	applyInstallerOptions(e.App, repo)
	go watchAlerts(e)
	w.root = newRoot(e, prompts, creds, dialerWith, trayIcon)
	defer selfupdate.Config().Start().Stop()
	return e.App.Run(func() giode.Element { return w.root })
}
