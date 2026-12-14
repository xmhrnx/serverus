package settings

import (
	"context"

	"github.com/xmhrnx/giode/v2/system/biometric"

	"github.com/xmhrnx/serverus/internal/domain"
)

// Prevent a late authentication result from overriding another choice.
func (p *Page) changeAppLock(enabled bool) {
	if !enabled {
		p.saveAppLock(false, "App lock off")
		return
	}
	p.appLock.Disabled(true)
	p.env.Async(func() error {
		return biometric.Authenticate(context.Background(), p.env.App, biometric.Options{Reason: "Turn on the app lock", AllowPasscode: true})
	}, func(err error) {
		p.appLock.Disabled(false)
		if err != nil {
			p.appLock.SetChecked(false)
			p.env.Fail("Turn on the app lock", err)
			return
		}
		p.saveAppLock(true, "App lock on")
	})
}

func (p *Page) saveAppLock(enabled bool, action string) {
	p.update(func(s *domain.Settings) { s.AppLock = enabled })
	saved := p.env.Repo.Settings().AppLock
	p.appLock.SetChecked(saved)
	if saved == enabled {
		p.env.Record("", action, "", nil)
	}
}
