// Package dialogs holds the app-wide modal dialogs: confirmations,
// credential and host key prompts, and the server editor.
package dialogs

import (
	"context"
	"time"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/dialog"

	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// Confirm asks the user to confirm an action.
type Confirm struct {
	open bool
	// pending is set while a shown request has neither run nor been
	// declined; closing the dialog any other way counts as declining.
	pending bool
	req     env.Confirmation
	env     *env.Env
	opened  time.Time // when it opened, the scene's start
	running bool      // the request's Run is running
	dialog  *dialog.Dialog
	cancel  *giode.ButtonElement
	ok      *giode.ButtonElement
	danger  *giode.ButtonElement
}

// NewConfirm returns the confirmation dialog.
func NewConfirm(e *env.Env) *Confirm {
	c := &Confirm{env: e}
	c.cancel = widgets.Button(widgets.Secondary, "Cancel", "").OnClick(func() { c.open = false })
	run := func() {
		c.pending = false
		if c.req.OnConfirm != nil {
			giode.AfterLayout(c.req.OnConfirm)
		}
		if c.req.Run != nil {
			c.start()
			return
		}
		c.open = false
	}
	c.ok = widgets.Button(widgets.Primary, "Confirm", "").OnClick(run)
	c.danger = widgets.Button(widgets.Danger, "Delete", "").OnClick(run)
	c.dialog = giode.Dialog(&c.open, c.content, widgets.DialogPanel)
	return c
}

// Show opens the dialog for req.
func (c *Confirm) Show(req env.Confirmation) {
	if req.Action == "" {
		req.Action = "Confirm"
	}
	if c.running {
		return // one action at a time; the running one keeps the dialog
	}
	c.decline()
	c.req, c.pending, c.opened = req, true, time.Now()
	c.ok.Label(req.Action)
	c.danger.Label(req.Action)
	c.open = true
}

// afterAccept is the least a scene keeps playing after the click.
const afterAccept = 2500 * time.Millisecond

// start runs the request's Run with the dialog open, then closes it
// once Run is done and the scene has played MinPlay.
func (c *Confirm) start() {
	req, opened, accepted := c.req, c.opened, time.Now()
	c.running = true
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		err := req.Run(ctx)
		cancel()
		if req.Scene != nil && !c.muggle() {
			// The scene plays out, and stays a moment after the click
			// however quick the action was.
			until := opened.Add(req.MinPlay)
			if a := accepted.Add(afterAccept); a.After(until) {
				until = a
			}
			time.Sleep(time.Until(until))
		}
		c.env.App.Post(func() {
			c.running, c.open = false, false
			if req.OnDone != nil {
				req.OnDone(err)
			}
		})
	}()
}

func (c *Confirm) muggle() bool { return c.env.Scenes == nil || c.env.Scenes.Muggle() }
