package bootstrap

import (
	"image"
	"log"
	"sync/atomic"
	"time"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/assets"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/shell"
	"github.com/xmhrnx/serverus/internal/ui/theme"
)

type window struct {
	root *shell.Root
}

func (w *window) newApp(e *env.Env) *giode.App {
	settings := e.Repo.Settings()
	var awaySince atomic.Int64
	return giode.New(giode.Config{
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
			if w.root != nil {
				w.root.HandleDrop(paths)
			}
		},
		// The app lock comes back after a minute away (minimized, or in
		// the background on a phone).
		OnBackground: func() { awaySince.Store(time.Now().UnixNano()) },
		OnForeground: func() {
			if t := awaySince.Swap(0); t != 0 && time.Since(time.Unix(0, t)) > time.Minute && w.root != nil {
				e.App.Post(w.root.Lock)
			}
		},
		OnShutdown: func() {
			if e.Sessions != nil {
				e.Sessions.DisconnectAll()
			}
		},
	})
}
