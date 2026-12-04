package shell

import (
	"context"
	"time"

	"github.com/xmhrnx/serverus/internal/ops"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/scenes"
)

func (p *PowerControl) confirmNow(a ops.PowerAction) {
	name := p.sess.Server().Name
	msg := "Programs on " + name + " are stopped and everyone signed in is disconnected."
	if a == ops.PowerOff {
		msg += " It stays off until someone turns it on"
		if p.sess.Server().CanWake() {
			msg += " or you wake it from here"
		}
		msg += "."
	} else {
		msg += " Connect again once it's back up."
	}
	pw, ok := p.power()
	if !ok {
		return
	}
	// The scene plays in the prompt, which stays open until the command
	// is done, and long enough for the scene to play out.
	scene, working, minPlay := scenes.Tower, "Shutting down…", 6*time.Second
	if a == ops.PowerReboot {
		scene, working, minPlay = scenes.Always, "Restarting…", 4500*time.Millisecond
	}
	p.env.Confirm(env.Confirmation{
		Title: a.Label() + " " + name + "?", Message: msg, Action: a.Label(), Destructive: true,
		Scene: &scene, MinPlay: minPlay, Working: working,
		Run: func(ctx context.Context) error { return pw.Now(ctx, a) },
		OnDone: func(err error) {
			p.env.Record(name, a.Label(), "now", err)
			switch {
			case err != nil:
				p.env.Fail(a.Label()+" "+name, err)
			case a == ops.PowerReboot:
				p.env.Success(name + " is restarting")
			default:
				p.env.Success(name + " is shutting down")
			}
		},
	})
}
