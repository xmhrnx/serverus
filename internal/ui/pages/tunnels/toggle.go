package tunnels

import (
	"github.com/xmhrnx/serverus/internal/domain"
)

func (p *Page) toggle(t domain.Tunnel) {
	if p.env.Tunnels.Status(t.ID).Running {
		p.env.Tunnels.Stop(t.ID)
		p.env.Record(p.session.Server().Name, "Close tunnel", t.Name, nil)
		return
	}
	fw, err := p.session.Forwarder()
	if err != nil {
		p.env.Fail("Open "+t.Name, err)
		return
	}
	err = p.env.Tunnels.Start(t, fw)
	p.env.Record(p.session.Server().Name, "Open tunnel", t.Name+" on "+t.LocalAddress(), err)
	if err != nil {
		p.env.Fail("Open "+t.Name, err)
		return
	}
	p.env.Success("Tunnel open on " + t.LocalAddress())
}
