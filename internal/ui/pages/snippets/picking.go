package snippets

import (
	"github.com/xmhrnx/serverus/internal/domain"
)

// Show opens the dialog for s, with current preselected.
func (d *BroadcastDialog) Show(s domain.Snippet, current string) {
	d.snippet, d.results = s, nil
	d.servers = nil
	for _, srv := range d.env.Repo.Servers() {
		if srv.Protocol.Capabilities().Has(domain.CapExec) {
			d.servers = append(d.servers, srv)
		}
	}
	for _, srv := range d.servers {
		d.pick(srv).SetChecked(srv.ID == current)
	}
	d.open = true
}
