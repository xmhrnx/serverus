package files

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"github.com/xmhrnx/serverus/internal/transport"
	"github.com/xmhrnx/serverus/internal/ui/env"
)

// EditorDialog opens a text file on the server, edits it and saves it
// back.
type EditorDialog struct {
	env     *env.Env
	open    bool
	path    string
	loading bool
	err     string
	orig    string
	fsys    transport.FileSystem
	onSaved func()
	sudo    *Sudo

	text   *input.Input
	cancel *giode.ButtonElement
	save   *giode.ButtonElement
	dialog *dialog.Dialog
}
