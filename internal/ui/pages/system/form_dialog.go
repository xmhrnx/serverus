package system

import (
	"gioui.org/layout"
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/checkbox"
	"github.com/xmhrnx/giode/ui/components/dialog"
	"github.com/xmhrnx/giode/ui/components/input"

	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/theme"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// field is one input of a formDialog.
type field struct {
	label, hint, placeholder string
	secret                   bool
}

// formDialog asks for a few values and runs submit with them off the UI
// goroutine, showing its error in place.
type formDialog struct {
	env     *env.Env
	open    bool
	icon    string
	title   string
	sub     string
	fields  []field
	inputs  []*input.Input
	check   *checkbox.Checkbox
	checkOn bool
	err     string
	working bool
	submit  func(values []string, checked bool) error
	cancel  *giode.ButtonElement
	ok      *giode.ButtonElement
	dialog  *dialog.Dialog
}

func newFormDialog(e *env.Env, action string, fields []field, check string) *formDialog {
	d := &formDialog{env: e, fields: fields}
	for _, f := range fields {
		in := widgets.TextField(f.placeholder).Submit(func(string) { d.run() })
		if f.secret {
			in.Password(true)
		}
		d.inputs = append(d.inputs, in)
	}
	if check != "" {
		d.check = giode.Input.Checkbox(check, giode.Styles{Color: theme.Text, Background: theme.Primary, BorderColor: theme.Border, FontSize: theme.TextSm})
	}
	d.cancel = widgets.Button(widgets.Secondary, "Cancel", "").OnClick(func() { d.open = false })
	d.ok = widgets.Button(widgets.Primary, action, "check").OnClick(d.run)
	d.dialog = giode.Dialog(&d.open, d.content, widgets.DialogPanel)
	return d
}

// Show opens the dialog empty, running submit on confirm.
func (d *formDialog) Show(icon, title, sub string, submit func(values []string, checked bool) error) {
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

func (d *formDialog) run() {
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

func (d *formDialog) content() giode.Element {
	rows := []giode.Element{}
	for i, f := range d.fields {
		rows = append(rows, widgets.FormField(f.label, f.hint, d.inputs[i]))
	}
	if d.check != nil {
		rows = append(rows, d.check)
	}
	if d.err != "" {
		rows = append(rows, widgets.Banner("circle-alert", theme.Danger, d.err))
	}
	footer := []giode.Element{d.cancel, d.ok}
	if d.working {
		footer = []giode.Element{giode.Spinner(giode.Styles{Width: 20, Height: 20, Color: theme.Primary})}
	}
	return widgets.DialogFrame(d.icon, d.title, d.sub, 440, giode.Stack(giode.Styles{Width: -1, Gap: theme.Space4}, rows...), footer...)
}

// Layout draws the dialog while it's open.
func (d *formDialog) Layout(gtx layout.Context) layout.Dimensions { return d.dialog.Layout(gtx) }
