package shell

import (
	"time"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/session"
	"github.com/xmhrnx/serverus/internal/ui/scenes"
)

// view returns the server's workspace, creating it on first use.
func (r *Root) view(s domain.Server) *ServerView {
	if v, ok := r.views[s.ID]; ok {
		return v
	}
	id := s.ID
	v := NewServerView(r.env, r.env.Sessions.Get(s), func() {
		if cur, ok := r.env.Repo.Server(id); ok {
			r.editor.Edit(cur)
		}
	})
	r.views[s.ID] = v
	return v
}

func (r *Root) selectServer(s domain.Server) {
	r.selected, r.showSettings, r.showFleet, r.navOn = s.ID, false, false, false
	r.view(s)
	sess := r.env.Sessions.Get(s)
	if st, _ := sess.State(); st == session.Disconnected {
		sess.Connect()
	}
}

// saved updates sessions after the editor saved a server.
func (r *Root) saved(s domain.Server) {
	sess := r.env.Sessions.Get(s)
	sess.SetServer(s)
	if st, _ := sess.State(); st == session.Connected || st == session.Failed {
		r.env.Info("Saved. Reconnect to use the new connection settings.")
	}
	r.selectServer(s)
	// A server just added gets Serverus's welcome while it connects.
	if time.Since(s.CreatedAt) < time.Minute {
		start := time.Now()
		r.env.Scenes.While(scenes.Classroom, func() bool {
			// The connection starts in the background: give it a moment
			// to report Connecting.
			st, _ := sess.State()
			return st == session.Connecting || st == session.Disconnected && time.Since(start) < 3*time.Second
		})
	}
}

// showOverview shows the dashboard of every server.
func (r *Root) showOverview() {
	r.showFleet, r.showSettings, r.navOn = true, false, false
}
