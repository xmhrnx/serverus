package dialogs

import (
	"context"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"github.com/xmhrnx/serverus/internal/ui/async"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// OutputDialog shows a command's text output — logs, a status report —
// in a scrollable, selectable monospaced view with refresh and copy.
type OutputDialog struct {
	env    *env.Env
	open   bool
	title  string
	sub    string
	icon   string
	load   func(ctx context.Context) (string, error)
	data   *async.Resource[string]
	scroll *scroll.Scroll

	refresh *widgets.ToolButton
	copyBtn *widgets.ToolButton
	close   *giode.ButtonElement
	dialog  *dialog.Dialog
}
