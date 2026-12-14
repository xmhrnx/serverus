// Package shell is the app's frame: the title bar, the sidebar listing
// servers, and the workspace of the selected server with its pages.
package shell

import (
	"github.com/xmhrnx/giode/v2/ui/components/drawer"

	"github.com/xmhrnx/serverus/internal/ui/dialogs"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/pages/activity"
	"github.com/xmhrnx/serverus/internal/ui/pages/fleet"
	"github.com/xmhrnx/serverus/internal/ui/pages/settings"
	"github.com/xmhrnx/serverus/internal/ui/scenes"
	"github.com/xmhrnx/serverus/internal/ui/tray"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// Prompts are the app-wide dialogs connections use.
type Prompts struct {
	Secret  *dialogs.SecretPrompt
	HostKey *dialogs.HostKeyPrompt
}

// Root is the whole window.
type Root struct {
	env *env.Env

	selected string
	place    place
	views    map[string]*ServerView

	sidebar   *Sidebar
	welcome   *Welcome
	settings  *settings.Page
	fleet     *fleet.Page
	activity  *activity.Page
	editor    *dialogs.ServerDialog
	confirm   *dialogs.Confirm
	prompts   Prompts
	transfers *TransfersPanel
	drawer    *drawer.Drawer
	drawerOn  bool
	nav       *drawer.Drawer
	navOn     bool
	navBtn    *widgets.ToolButton
	transBtn  *widgets.ToolButton
	themeBtn  *widgets.ToolButton
	tray      *tray.Tray
	scenes    *scenes.Overlay
	// locked covers everything with the lock screen.
	locked bool
	lock   *LockScreen
}

// Config is what the shell needs besides the environment.
type Config struct {
	DataDir string
	Prompts Prompts
	Creds   *dialogs.Credentials
	Dialers dialogs.DialerFactory
	// Tray is the tray icon, nil where there's none.
	Tray *tray.Tray
}
