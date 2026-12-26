// Package drives is the page for disks: see what's plugged in, mount and
// unmount volumes, and power drives off before unplugging them, without
// typing commands.
package drives

import (
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"

	"github.com/xmhrnx/serverus/internal/ops"
	"github.com/xmhrnx/serverus/internal/session"
	"github.com/xmhrnx/serverus/internal/ui/async"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// Page lists a machine's drives.
type Page struct {
	env     *env.Env
	session *session.Session
	openDir func(string)
	data    *async.Resource[[]ops.Drive]
	busy    map[string]bool // device paths with an action running
	show    *segmented.Control
	refresh *widgets.ToolButton
	scroll  *scroll.Scroll
	cards   *giode.KeyedCache[string, *DriveCard]
	volRows *giode.KeyedCache[string, *VolumeRow]
	mountTo *MountDialog
	inUse   *BusyDialog
}

// rescanEvery is how often the list is read again, to notice drives
// being plugged in and out.
const rescanEvery = 5 * time.Second

func (p *Page) drives() (ops.Drives, bool) {
	ex, err := p.session.Executor()
	if err != nil {
		return ops.Drives{}, false
	}
	return ops.Drives{Exec: ex, OS: p.session.OS()}, true
}
