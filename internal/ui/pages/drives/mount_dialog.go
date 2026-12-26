package drives

import (
	"path"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"github.com/xmhrnx/serverus/internal/ops"
)

// MountDialog asks which folder to mount a volume on.
type MountDialog struct {
	open    bool
	volume  ops.Volume
	root    string // where mounts usually go
	working bool
	err     string
	// mount runs the mount off the UI goroutine and reports back.
	mount func(v ops.Volume, dir string, overlay bool, done func(error))

	folder  *input.Input
	overlay *checkbox.Checkbox
	cancel  *giode.ButtonElement
	ok      *giode.ButtonElement
	dialog  *dialog.Dialog
}

// Show opens the dialog for v on a machine running os, suggesting a folder named after it.
func (d *MountDialog) Show(v ops.Volume, os string) {
	d.root = "/mnt"
	if os == "darwin" {
		d.root = "/Volumes"
	}
	d.volume, d.err, d.working = v, "", false
	name := v.Label
	if name == "" {
		name = v.Name
	}
	d.folder.SetText(path.Join(d.root, strings.ReplaceAll(name, " ", "_")))
	d.overlay.SetChecked(false)
	d.open = true
	d.folder.Focus()
}
