package shell

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/session"
)

// ConnectionPanel fills the workspace while the server isn't connected:
// a connect prompt, progress, or what went wrong with a retry.
type ConnectionPanel struct {
	sess    *session.Session
	power   *PowerControl
	connect *giode.ButtonElement
	retry   *giode.ButtonElement
	edit    *giode.ButtonElement
}
