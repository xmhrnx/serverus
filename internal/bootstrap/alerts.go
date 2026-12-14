package bootstrap

import (
	"time"

	"github.com/xmhrnx/giode/v2/system/notification"

	"github.com/xmhrnx/serverus/internal/alerts"
	"github.com/xmhrnx/serverus/internal/session"
	"github.com/xmhrnx/serverus/internal/ui/env"
)

// alertEvery is how often connected servers are checked against the
// alert limits.
const alertEvery = 10 * time.Second

// watchAlerts checks every connected server's readings against the
// alert limits, and tells the user about crossings: a notification when
// the window isn't in front, a toast when it is, and a line in the
// activity log.
func watchAlerts(e *env.Env) {
	w := alerts.New()
	for range time.Tick(alertEvery) {
		limits := e.Repo.Settings().Normalized().Alerts
		for _, srv := range e.Repo.Servers() {
			s, ok := e.Sessions.Lookup(srv.ID)
			if !ok {
				continue
			}
			if st, _ := s.State(); st != session.Connected {
				continue
			}
			snap, ok := s.Metrics()
			if !ok {
				continue
			}
			for _, a := range w.Check(srv.Name, snap, *limits) {
				a := a
				e.Record(srv.Name, "Alert", a.Body, nil)
				e.App.Post(func() {
					if e.App.Focused() {
						e.Info(a.Title + " — " + a.Body)
						return
					}
					_ = notification.Notify(e.App, a.Title, a.Body)
				})
			}
		}
	}
}
