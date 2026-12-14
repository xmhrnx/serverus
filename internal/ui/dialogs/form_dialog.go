package dialogs

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"github.com/xmhrnx/serverus/internal/ui/env"
)

// Field is one input of a FormDialog.
type Field struct {
	Label, Hint, Placeholder string
	Secret                   bool
}

// FormDialog asks for a few values and runs submit with them off the UI
// goroutine, showing its error in place.
type FormDialog struct {
	env     *env.Env
	open    bool
	icon    string
	title   string
	sub     string
	fields  []Field
	inputs  []*input.Input
	check   *checkbox.Checkbox
	err     string
	working bool
	submit  func(values []string, checked bool) error
	cancel  *giode.ButtonElement
	ok      *giode.ButtonElement
	dialog  *dialog.Dialog
}

// Show opens the dialog empty, running submit on confirm.
func (d *FormDialog) Show(icon, title, sub string, submit func(values []string, checked bool) error) {
	d.icon, d.title, d.sub, d.submit, d.err, d.working = icon, title, sub, submit, "", false
	for _, in := range d.inputs {
		in.SetText("")
	}
	if d.check != nil {
		d.check.SetChecked(false)
	}
	d.open = true
	if len(d.inputs) > 0 {
		d.inputs[0].Focus()
	}
}

func (d *FormDialog) run() {
	if d.working {
		return
	}
	values := make([]string, len(d.inputs))
	for i, in := range d.inputs {
		values[i] = in.Text()
	}
	checked := d.check != nil && d.check.Checked()
	d.working, d.err = true, ""
	d.env.Async(func() error { return d.submit(values, checked) }, func(err error) {
		d.working = false
		if err != nil {
			d.err = err.Error()
			return
		}
		d.open = false
	})
}
