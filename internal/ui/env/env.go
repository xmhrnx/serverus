// Package env holds the services every view needs, created once at
// startup and passed down: the app window, storage, sessions, transfers,
// tunnels, notifications and confirmations.
package env

import (
	"context"
	"time"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/audit"
	"github.com/xmhrnx/serverus/internal/session"
	"github.com/xmhrnx/serverus/internal/storage"
	"github.com/xmhrnx/serverus/internal/transfer"
	"github.com/xmhrnx/serverus/internal/tunnel"
	"github.com/xmhrnx/serverus/internal/ui/scenes"
)

// Env is the dependency container of the UI.
type Env struct {
	App       *giode.App
	Repo      *storage.Repository
	Secrets   storage.Secrets
	Sessions  *session.Manager
	Tunnels   *tunnel.Manager
	Transfers *transfer.Queue
	Toasts    *giode.ToasterElement
	// Scenes plays the wizarding scenes while the app waits.
	Scenes *scenes.Director
	// Activity is the activity log.
	Activity *audit.Log
	// DataDir is the folder the workspace, the log and recordings live in.
	DataDir string

	// confirm opens the shared confirmation dialog; set by the shell.
	confirm func(Confirmation)
}

// Confirmation describes a question to the user before an action.
type Confirmation struct {
	Title   string
	Message string
	Action  string // the confirming button's label
	// Destructive styles the button as dangerous; it's skipped when
	// the user turned confirmations off.
	Destructive bool
	OnConfirm   func()
	// OnCancel, when set, runs if the user declines or dismisses it.
	OnCancel func()

	// Run, when set, is the action itself: the dialog stays open while
	// it runs, off the UI goroutine, showing Working, then closes and
	// calls OnDone with its result on the UI goroutine.
	Run     func(ctx context.Context) error
	OnDone  func(err error)
	Working string // "Shutting down…"
	// Scene plays in the dialog, from when it opens until Run is done,
	// unless Muggle mode is on. MinPlay keeps the dialog open at least
	// that long after it opened, so a quick action still lets the scene
	// play out.
	Scene   *scenes.Scene
	MinPlay time.Duration
}

// SetConfirmer installs the function showing confirmations.
func (e *Env) SetConfirmer(fn func(Confirmation)) { e.confirm = fn }

// Confirm asks before running c.OnConfirm or c.Run.
func (e *Env) Confirm(c Confirmation) {
	if e.confirm == nil || c.Destructive && !e.Repo.Settings().ConfirmDestructive {
		e.runConfirmed(c)
		return
	}
	e.confirm(c)
}

// runConfirmed runs c without asking, its scene in the corner.
func (e *Env) runConfirmed(c Confirmation) {
	if c.OnConfirm != nil {
		c.OnConfirm()
	}
	if c.Run == nil {
		return
	}
	end := func() {}
	if c.Scene != nil && e.Scenes != nil {
		end = e.Scenes.Begin(*c.Scene)
	}
	e.Async(func() error {
		defer end()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		return c.Run(ctx)
	}, func(err error) {
		if c.OnDone != nil {
			c.OnDone(err)
		}
	})
}

// Record adds what was done to server (a name, "" for the app) to the
// activity log, with err when it failed.
func (e *Env) Record(server, action, detail string, err error) {
	if e.Activity == nil {
		return
	}
	entry := audit.Entry{Server: server, Action: action, Detail: detail}
	if err != nil {
		entry.Error = err.Error()
	}
	if writeErr := e.Activity.Record(entry); writeErr != nil {
		e.App.Post(func() { e.Fail("Save activity", writeErr) })
	}
}
