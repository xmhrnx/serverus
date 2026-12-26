package shell

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/ui/env"
)

func (r *Root) confirmDelete(s domain.Server) {
	r.env.Confirm(env.Confirmation{
		Title:       "Delete " + s.Name + "?",
		Message:     "The server, its tunnels and its saved credentials are removed from Serverus. Nothing changes on the server itself.",
		Action:      "Delete server",
		Destructive: true,
		// Without the question this runs in the click itself, while the
		// view it closes is still being drawn.
		OnConfirm: func() { giode.AfterLayout(func() { r.deleteServer(s) }) },
	})
}

// deleteServer forgets s and ends everything it had open.
func (r *Root) deleteServer(s domain.Server) {
	if err := r.env.Repo.DeleteServer(s.ID); err != nil {
		r.env.Record(s.Name, "Delete server", s.Subtitle(), err)
		r.env.Fail("Delete "+s.Name, err)
		return
	}
	if v, ok := r.views[s.ID]; ok {
		v.Close()
		delete(r.views, s.ID)
	}
	if r.selected == s.ID {
		r.selected = ""
	}
	// Closing connections waits for the network, and the system's
	// credential store may ask the user something first.
	r.env.Async(func() error {
		r.env.Sessions.Remove(s.ID)
		r.env.Tunnels.StopServer(s.ID)
		return r.env.Secrets.ForgetServer(s.ID)
	}, func(err error) {
		r.env.Record(s.Name, "Delete server", s.Subtitle(), err)
		r.env.Fail("Remove saved credentials for "+s.Name, err)
	})
}
