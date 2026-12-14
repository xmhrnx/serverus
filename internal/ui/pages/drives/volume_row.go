package drives

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/ops"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// VolumeRow is one file system of a drive: what it is, how full, and
// mount, open and unmount.
type VolumeRow struct {
	page    *Page
	volume  ops.Volume
	mount   *giode.ButtonElement
	unmount *giode.ButtonElement
	open    *widgets.ToolButton
	mountTo *widgets.ToolButton
	// Icon-only versions for phones.
	mountIcon   *widgets.ToolButton
	unmountIcon *widgets.ToolButton
}

// Set shows v.
func (r *VolumeRow) Set(v ops.Volume) { r.volume = v }
