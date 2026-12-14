package shell

import (
	"github.com/xmhrnx/serverus/internal/wol"
)

// Wake sends the server a Wake-on-LAN packet.
func (p *PowerControl) Wake() {
	srv := p.sess.Server()
	p.env.Async(func() error { return wol.Wake(srv.MAC, srv.Host) }, func(err error) {
		if err != nil {
			p.env.Fail("Wake "+srv.Name, err)
			return
		}
		p.env.Info("Sent the wake-up call to " + srv.Name + "; connect once it has started")
	})
}
