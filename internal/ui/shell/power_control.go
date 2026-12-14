package shell

import (
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/menu"

	"github.com/xmhrnx/serverus/internal/ops"
	"github.com/xmhrnx/serverus/internal/session"
	"github.com/xmhrnx/serverus/internal/ui/dialogs/power"
	"github.com/xmhrnx/serverus/internal/ui/env"
)

// PowerControl shuts a server down or restarts it, now or later, and
// wakes it with Wake-on-LAN once it's off.
type PowerControl struct {
	env  *env.Env
	sess *session.Session

	menu     *menu.Menu
	trigger  giode.Element
	schedule *power.Dialog
	wake     *giode.ButtonElement

	pending    ops.Scheduled
	hasPending bool
	menuFor    bool // hasPending when the menu was built
	checked    time.Time
	checking   bool
}

// pendingEvery is how often a connected server is asked whether a
// shutdown is scheduled.
const pendingEvery = 30 * time.Second
