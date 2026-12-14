package dialogs

import (
	"context"
)

// Show opens the dialog and runs load.
func (d *OutputDialog) Show(icon, title, subtitle string, load func(ctx context.Context) (string, error)) {
	d.icon, d.title, d.sub, d.load = icon, title, subtitle, load
	d.data.Reset()
	d.data.Reload(load)
	d.scroll.ScrollToBottom()
	d.open = true
}
