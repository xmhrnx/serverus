package tunnels

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/session"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// Page lists a server's tunnels.
type Page struct {
	env     *env.Env
	session *session.Session

	add     *giode.ButtonElement
	addIcon *widgets.ToolButton
	dialog  *Dialog
	scroll  *scroll.Scroll
	toggles *giode.KeyedCache[string, *widgets.ToolButton]
	edits   *giode.KeyedCache[string, *widgets.ToolButton]
	copies  *giode.KeyedCache[string, *widgets.ToolButton]
	deletes *giode.KeyedCache[string, *widgets.ToolButton]
}

func (p *Page) find(id string) (domain.Tunnel, bool) {
	for _, t := range p.env.Repo.Tunnels(p.session.Server().ID) {
		if t.ID == id {
			return t, true
		}
	}
	return domain.Tunnel{}, false
}
