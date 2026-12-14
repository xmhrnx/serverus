package bootstrap

import (
	"github.com/xmhrnx/giode/v2/system/notification"
	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/session"
	"github.com/xmhrnx/serverus/internal/ui/dialogs"
	"github.com/xmhrnx/serverus/internal/ui/env"
)

// sessionHooks opens auto-start tunnels when a server connects, closes
// its tunnels and tells the user when it drops, and asks for the sudo
// password when an action needs root.
func sessionHooks(e *env.Env, prompt *dialogs.SecretPrompt) session.Hooks {
	return session.Hooks{
		SudoPassword: func(s *session.Session, retry bool) (string, bool) {
			srv := s.Server()
			user := srv.Username
			if user == "" {
				user = "your user"
			}
			a := prompt.Ask(dialogs.SecretRequest{
				Title:   "Administrator password",
				Message: "This needs root on " + srv.Name + ". Enter the sudo password for " + user + "; it's kept until you disconnect.",
				Label:   "Password",
				Hidden:  true,
				Retry:   retry,
			})
			return a.Value, a.OK
		},
		OnConnect: func(s *session.Session) {
			srv := s.Server()
			e.Record(srv.Name, "Connect", srv.Subtitle(), nil)
			if srv.Protocol == domain.ProtocolSSH && srv.MAC == "" {
				go learnMAC(e, s)
			}
			fw, err := s.Forwarder()
			if err != nil {
				return
			}
			for _, t := range e.Repo.Tunnels(srv.ID) {
				if t.AutoStart {
					if err := e.Tunnels.Start(t, fw); err != nil {
						e.Fail("Open tunnel "+t.Name, err)
					}
				}
			}
		},
		OnDisconnect: func(s *session.Session, err error) {
			srv := s.Server()
			e.Record(srv.Name, "Disconnect", srv.Subtitle(), err)
			e.Tunnels.StopServer(srv.ID)
			if err == nil {
				return
			}
			e.Fail(srv.Name+" disconnected", err)
			if e.Repo.Settings().NotifyOnDisconnect && !e.App.Focused() {
				_ = notification.Notify(e.App, srv.Name+" disconnected", err.Error())
			}
		},
	}
}
