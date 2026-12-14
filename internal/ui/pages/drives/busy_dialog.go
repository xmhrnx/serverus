package drives

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"

	"github.com/xmhrnx/serverus/internal/ops"
)

// BusyDialog explains that a volume can't be unmounted because programs
// use it, lists them, and offers to stop them or unmount anyway.
type BusyDialog struct {
	open bool
	busy *ops.BusyError

	cancel *giode.ButtonElement
	stop   *giode.ButtonElement
	lazy   *giode.ButtonElement
	dialog *dialog.Dialog
}

// Show opens the dialog for b.
func (d *BusyDialog) Show(b *ops.BusyError) {
	d.busy = b
	d.open = true
}
