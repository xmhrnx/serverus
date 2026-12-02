package settings

import (
	"gioui.org/layout"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// Layout draws the page.
func (p *Page) Layout(gtx layout.Context) layout.Dimensions {
	return widgets.WithOverlays(p.scroll, p.workspace.seal, p.workspace.unseal).Layout(gtx)
}
