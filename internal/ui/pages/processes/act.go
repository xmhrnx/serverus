package processes

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/xmhrnx/serverus/internal/ops"
	"github.com/xmhrnx/serverus/internal/ui/env"
)

func (p *Page) signal(pr ops.Process, sig ops.Signal) {
	action := "Send SIG" + string(sig)
	if p.session.OS() == "windows" {
		action = "End process"
	}
	run := func() {
		procs, err := p.session.Processes()
		if err != nil {
			return
		}
		p.env.Async(func() error {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			return procs.Signal(ctx, pr.PID, sig)
		}, func(err error) {
			p.env.Record(p.session.Server().Name, action, fmt.Sprintf("%s (%d)", pr.Name, pr.PID), err)
			if errors.Is(err, ops.ErrProcessGone) {
				p.env.Info(fmt.Sprintf("%s (%d) has already exited", pr.Name, pr.PID))
				p.load()
				return
			}
			if err != nil {
				p.env.Fail(fmt.Sprintf("Signal %s (%d)", pr.Name, pr.PID), err)
				return
			}
			p.env.Success(fmt.Sprintf("%s: %s (%d)", action, pr.Name, pr.PID))
			p.load()
			if svc := pr.Service(); svc != "" && sig != ops.SignalHup {
				p.checkRestarted(pr, svc)
			}
		})
	}
	if sig == ops.SignalHup {
		run()
		return
	}
	msg := fmt.Sprintf("%s: %d (%s)", action, pr.PID, pr.Command)
	if pr.User != "" {
		msg += ", run by " + pr.User
	}
	msg += "."
	if svc := pr.Service(); svc != "" {
		msg += " It belongs to " + svc + ", which systemd may start again right away; use Stop service to keep it stopped."
	}
	p.env.Confirm(env.Confirmation{
		Title:       fmt.Sprintf("Stop %s?", pr.Name),
		Message:     msg,
		Action:      map[ops.Signal]string{ops.SignalTerm: "Terminate", ops.SignalKill: "Kill"}[sig],
		Destructive: true,
		OnConfirm:   run,
	})
}
