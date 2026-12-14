// Package tunnels manages SSH port forwards: a local port that reaches
// a host and port on the server's side, like ssh -L.
package tunnels

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"

	"github.com/xmhrnx/serverus/internal/domain"
)

// Dialog adds and edits tunnels.
type Dialog struct {
	open    bool
	editing domain.Tunnel
	isNew   bool
	err     string
	onSave  func(domain.Tunnel) error

	name, bind, local, host, remote *input.Input
	auto                            *toggle.Switch
	cancel, save                    *giode.ButtonElement
	dialog                          *dialog.Dialog
}

// Add opens the editor for a new tunnel on serverID.
func (d *Dialog) Add(serverID string) {
	d.load(domain.Tunnel{ID: domain.NewID(), ServerID: serverID, RemoteHost: "localhost"}, true)
}

// Edit opens the editor for t.
func (d *Dialog) Edit(t domain.Tunnel) { d.load(t, false) }
