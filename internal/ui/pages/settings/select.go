package settings

import (
	"github.com/xmhrnx/serverus/internal/domain"
)

func (p *Page) update(fn func(*domain.Settings)) {
	s := p.env.Repo.Settings()
	fn(&s)
	if err := p.env.Repo.SaveSettings(s); err != nil {
		p.env.Fail("Save settings", err)
		return
	}
	if p.onChange != nil {
		p.onChange(p.env.Repo.Settings())
	}
}
