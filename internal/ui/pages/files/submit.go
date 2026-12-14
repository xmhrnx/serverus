package files

import (
	"strings"
)

func (d *NameDialog) submit() {
	name := strings.TrimSpace(d.field.Text())
	if name == "" || strings.Contains(name, "/") {
		d.err = "Enter a name without slashes."
		return
	}
	if err := d.onOK(name); err != nil {
		d.err = err.Error()
		return
	}
	d.open = false
}
