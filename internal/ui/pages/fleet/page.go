// Package fleet is the dashboard of every server at once: how many are
// up, what they're using, what needs attention, as cards the user
// arranges.
package fleet

import (
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/session"
	"github.com/xmhrnx/serverus/internal/ui/dashboard"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// Page is the fleet dashboard.
type Page struct {
	env        *env.Env
	open       func(domain.Server)
	board      *dashboard.Board
	scroll     *scroll.Scroll
	connectAll *giode.ButtonElement
	connectBtn *widgets.ToolButton
	servers    *ServersCard
	cached     []row
	rowsAt     time.Time
}

// connectEvery connects the servers that aren't connected or
// connecting.
func (p *Page) connectEvery() {
	for _, srv := range p.env.Repo.Servers() {
		s := p.env.Sessions.Get(srv)
		if st, _ := s.State(); st == session.Disconnected || st == session.Failed {
			s.Connect()
		}
	}
}
