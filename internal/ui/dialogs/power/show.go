package power

import (
	"time"

	"github.com/xmhrnx/serverus/internal/ops"
)

// Show opens the dialog for the server named server; onSubmit runs
// with the choice.
func (d *Dialog) Show(server string, onSubmit func(ops.PowerAction, time.Duration)) {
	d.server, d.onSubmit, d.err = server, onSubmit, ""
	d.minutes.SetText("")
	d.open = true
}
