package settings

import (
	"context"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/system/biometric"
	"github.com/xmhrnx/giode/ui/components/toggle"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/ui/theme"
)

// newAppLock is the switch for the app lock. Turning it on checks the
// fingerprint, face or PIN once, so nobody locks themselves out.
func (p *Page) newAppLock(on bool) *toggle.Switch {
	t := giode.Input.Switch("Lock Serverus with my fingerprint, face or PIN", giode.Styles{Color: theme.Text, FontSize: theme.TextBase})
	t.SetChecked(on)
	return t.OnChange(func(v bool) {
		if !v {
			p.update(func(s *domain.Settings) { s.AppLock = false })
			p.env.Record("", "App lock off", "", nil)
			return
		}
		go func() {
			err := biometric.Authenticate(context.Background(), p.env.App, biometric.Options{Reason: "Turn on the app lock", AllowPasscode: true})
			p.env.App.Post(func() {
				if err != nil {
					t.SetChecked(false)
					p.env.Fail("Turn on the app lock", err)
					return
				}
				p.update(func(s *domain.Settings) { s.AppLock = true })
				p.env.Record("", "App lock on", "", nil)
			})
		}()
	})
}

// appLockRows is the switch, or why it isn't offered.
func (p *Page) appLockRows() []giode.Element {
	if biometric.Available() == biometric.None {
		return []giode.Element{giode.Text("The app lock needs a fingerprint reader or face recognition set up on this device.", theme.Caption)}
	}
	return []giode.Element{p.appLock, giode.Text("Serverus asks for it when it starts, when you lock it from the sidebar or with Ctrl/Cmd+L, and after a minute minimized or in the background.", theme.Caption.With(giode.Styles{LineHeight: 18}))}
}
