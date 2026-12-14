package drives

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/ops"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// DriveCard shows one drive and its volumes, with the eject action for
// drives that can be unplugged.
type DriveCard struct {
	page      *Page
	drive     ops.Drive
	eject     *giode.ButtonElement
	ejectIcon *widgets.ToolButton
}

// Set shows d.
func (c *DriveCard) Set(d ops.Drive) { c.drive = d }
