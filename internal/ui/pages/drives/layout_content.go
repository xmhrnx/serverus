package drives

import (
	"github.com/xmhrnx/serverus/internal/ops"
)

// row returns the volume row for v, kept across rescans.
func (p *Page) row(v ops.Volume) *VolumeRow {
	r := p.volRows.Get(v.Path, func() *VolumeRow { return NewVolumeRow(p) })
	r.Set(v)
	return r
}
