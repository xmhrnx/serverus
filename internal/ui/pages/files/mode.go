package files

import (
	"io/fs"
)

func (d *ChmodDialog) mode() fs.FileMode {
	var m fs.FileMode
	for i, b := range d.bits {
		if b.Checked() {
			m |= 1 << uint(8-i)
		}
	}
	return m
}
