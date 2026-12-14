package system

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"github.com/xmhrnx/serverus/internal/ui/env"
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
