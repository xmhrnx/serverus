package shell

import (
	"github.com/xmhrnx/giode/v2"
)

// Overlays are the menu and dialog, drawn above the workspace.
func (p *PowerControl) Overlays() []giode.Element { return []giode.Element{p.menu, p.schedule} }
