package files

import (
	"io/fs"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
)

// ChmodDialog edits a file's permission bits as a 3×3 grid.
type ChmodDialog struct {
	open   bool
	name   string
	bits   [9]*checkbox.Checkbox
	cancel *giode.ButtonElement
	ok     *giode.ButtonElement
	onOK   func(fs.FileMode)
	dialog *dialog.Dialog
}

// Ask opens the dialog for a file with mode.
func (d *ChmodDialog) Ask(name string, mode fs.FileMode, onOK func(fs.FileMode)) {
	d.name, d.onOK = name, onOK
	for i := range d.bits {
		d.bits[i].SetChecked(mode&(1<<uint(8-i)) != 0)
	}
	d.open = true
}
