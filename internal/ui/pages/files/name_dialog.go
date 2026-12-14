package files

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/input"
)

// NameDialog asks for a file or folder name: new folder, new file,
// rename.
type NameDialog struct {
	open   bool
	title  string
	icon   string
	err    string
	field  *input.Input
	cancel *giode.ButtonElement
	ok     *giode.ButtonElement
	onOK   func(name string) error
	dialog *dialog.Dialog
}

// Ask opens the dialog prefilled with value; onOK validates and applies
// the name, returning an error to show.
func (d *NameDialog) Ask(icon, title, action, value string, onOK func(string) error) {
	d.icon, d.title, d.onOK, d.err = icon, title, onOK, ""
	d.ok.Label(action)
	d.field.SetText(value)
	d.field.SelectAll()
	d.open = true
	d.field.Focus()
}
