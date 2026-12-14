package snippets

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/session"
	"github.com/xmhrnx/serverus/internal/ui/dialogs"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// Page lists the saved snippets and runs them against a server.
type Page struct {
	env     *env.Env
	session *session.Session
	toShell func(string)

	search    *widgets.SearchField
	add       *giode.ButtonElement
	addIcon   *widgets.ToolButton
	scroll    *scroll.Scroll
	edit      *EditDialog
	broadcast *BroadcastDialog
	output    *dialogs.OutputDialog
	buttons   *giode.KeyedCache[string, *widgets.ToolButton]
}

func (p *Page) find(id string) (domain.Snippet, bool) {
	for _, s := range p.env.Repo.Snippets() {
		if s.ID == id {
			return s, true
		}
	}
	return domain.Snippet{}, false
}
