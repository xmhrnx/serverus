package shell

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/session"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// TopBar is the selected server's header: who it is, how the connection
// is doing, and the connect and edit actions.
type TopBar struct {
	sess       *session.Session
	power      *PowerControl
	connect    *giode.ButtonElement
	disconnect *giode.ButtonElement
	edit       *widgets.ToolButton
	// Icon-only versions of the connect actions, for phones.
	connectIcon    *widgets.ToolButton
	disconnectIcon *widgets.ToolButton
}
