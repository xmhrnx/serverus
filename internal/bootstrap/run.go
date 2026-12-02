package bootstrap

import (
	"sync/atomic"

	"github.com/xmhrnx/giode/system/securestore"

	"fmt"
	"image"
	"log"
	"time"

	"github.com/xmhrnx/giode"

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
	"github.com/xmhrnx/serverus/internal/ui/shell"
	"github.com/xmhrnx/serverus/internal/ui/theme"
	"github.com/xmhrnx/serverus/internal/ui/tray"
)

// Run starts the app and returns when its window closes.
// awaySince is when the app last left the screen, in Unix nanoseconds.
var awaySince atomic.Int64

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
		Toasts:  giode.Toaster().Placement(giode.ToastBottomEnd).Max(4).Duration(5 * time.Second),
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
	var root *shell.Root
	e.App = giode.New(giode.Config{
		Title:     "Serverus",
		Size:      image.Pt(1380, 880),
		MinSize:   image.Pt(980, 640),
		Resizable: true,
		// The system draws the window frame, colored to match the app
		// and light or dark with its theme.
		NativeFrame: giode.NativeFrame{
			Appearance: giode.FrameAppearanceTheme,
			TitleBar:   theme.Sidebar,
			TitleText:  theme.Text,
			Border:     theme.Border,
			Corners:    giode.FrameCornersRound,
		},
		MinimizeToTray: settings.MinimizeToTray,
		CloseToTray:    settings.CloseToTray,
		// Started at login, wait in the tray rather than open a window.
		StartInTray:        giode.StartInTrayAtLogin,
		SingleInstanceLock: &giode.SingleInstanceLock{UniqueID: AppID},
		Center:             true,
		Background:         "theme.background",
		Icon:               assets.Icon,
		Logger:             log.Default(),
		LogLevel:           giode.LogLevelWarning,
		OnFileDrop: func(paths []string) {
			if root != nil {
				root.HandleDrop(paths)
			}
		},
		// The app lock comes back after a minute away (minimized, or in
		// the background on a phone).
		OnBackground: func() { awaySince.Store(time.Now().UnixNano()) },
		OnForeground: func() {
			if t := awaySince.Swap(0); t != 0 && time.Since(time.Unix(0, t)) > time.Minute && root != nil {
				e.App.Post(root.Lock)
			}
		},
		OnShutdown: func() {
			if e.Sessions != nil {
				e.Sessions.DisconnectAll()
			}
		},
	})

	prompts := shell.Prompts{Secret: dialogs.NewSecretPrompt(e.App), HostKey: dialogs.NewHostKeyPrompt(e.App)}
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
	root = shell.NewRoot(e, shell.Config{DataDir: dir, Prompts: prompts, Creds: creds, Dialers: dialerWith, Tray: trayIcon})
	return e.App.Run(func() giode.Element { return root })
}
