package system

import (
	"gioui.org/layout"
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/dialog"
	"github.com/xmhrnx/giode/ui/components/input"

	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/theme"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// textDialog edits a text, such as a crontab, and saves it off the UI
// goroutine, showing its error in place.
type textDialog struct {
	env     *env.Env
	open    bool
	title   string
	sub     string
	hint    string
	err     string
	working bool
	save    func(text string) error
	text    *input.Input
	cancel  *giode.ButtonElement
	ok      *giode.ButtonElement
	dialog  *dialog.Dialog
}

func newTextDialog(e *env.Env) *textDialog {
	d := &textDialog{env: e}
	d.text = giode.Input.Text("", giode.Styles{
		Background: theme.Sunken, Color: theme.Text, BorderColor: theme.Border, BorderWidth: 1, BorderRadius: theme.RadiusMd,
		Padding: giode.UniformInset(theme.Space3), FontFamily: theme.Mono, FontSize: theme.TextSm, Height: 320, Width: -1, LineHeight: 19,
	}).Multiline(true).SubmitOn(giode.SubmitNever)
	d.cancel = widgets.Button(widgets.Secondary, "Cancel", "").OnClick(func() { d.open = false })
	d.ok = widgets.Button(widgets.Primary, "Save", "save").OnClick(d.run)
	d.dialog = giode.Dialog(&d.open, d.content, widgets.DialogPanel)
	return d
}

// Show opens text for editing; save runs with the edited text.
func (d *textDialog) Show(title, sub, hint, text string, save func(string) error) {
	d.title, d.sub, d.hint, d.save, d.err, d.working = title, sub, hint, save, "", false
	d.text.SetText(text)
	d.open = true
	d.text.Focus()
}

func (d *textDialog) run() {
	if d.working {
		return
	}
	text := d.text.Text()
	d.working, d.err = true, ""
	d.env.Async(func() error { return d.save(text) }, func(err error) {
		d.working = false
		if err != nil {
			d.err = err.Error()
			return
		}
		d.open = false
	})
}

func (d *textDialog) content() giode.Element {
	rows := []giode.Element{d.text}
	if d.hint != "" {
		rows = append(rows, giode.Text(d.hint, theme.Caption.With(giode.Styles{LineHeight: 17})))
	}
	if d.err != "" {
		rows = append(rows, widgets.Banner("circle-alert", theme.Danger, d.err))
	}
	footer := []giode.Element{d.cancel, d.ok}
	if d.working {
		footer = []giode.Element{giode.Spinner(giode.Styles{Width: 20, Height: 20, Color: theme.Primary})}
	}
	return widgets.DialogFrame("file-text", d.title, d.sub, 640, giode.Stack(giode.Styles{Width: -1, Gap: theme.Space3}, rows...), footer...)
}

// Layout draws the dialog while it's open.
func (d *textDialog) Layout(gtx layout.Context) layout.Dimensions { return d.dialog.Layout(gtx) }
