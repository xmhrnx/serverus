package shell

import (
	"context"
	"errors"
	"runtime"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/system/biometric"

	"github.com/xmhrnx/serverus/internal/ui/theme"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// LockScreen covers the window until the device's biometric check (or
// its PIN or password) passes.
type LockScreen struct {
	r       *Root
	unlock  *giode.ButtonElement
	asking  bool
	message string
}

func newLockScreen(r *Root) *LockScreen {
	l := &LockScreen{r: r}
	l.unlock = widgets.Button(widgets.Primary, "Unlock", "lock").OnClick(l.ask)
	return l
}

// Lock locks the app, when the app lock is on.
func (r *Root) Lock() {
	if r.env.Repo.Settings().AppLock && biometric.Available() != biometric.None {
		r.locked = true
		r.env.Record("", "Lock Serverus", "", nil)
	}
}

// ask shows the system's prompt and unlocks when it passes.
func (l *LockScreen) ask() {
	if l.asking {
		return
	}
	l.asking, l.message = true, ""
	if runtime.GOOS == "linux" {
		l.message = "Touch the fingerprint sensor"
	}
	go func() {
		err := biometric.Authenticate(context.Background(), l.r.env.App, biometric.Options{Reason: "Unlock Serverus", AllowPasscode: true})
		l.r.env.App.Post(func() {
			l.asking = false
			switch {
			case err == nil:
				l.r.locked, l.message = false, ""
				l.r.env.Record("", "Unlock Serverus", "", nil)
			case errors.Is(err, biometric.ErrCanceled):
				l.message = ""
			default:
				l.message = err.Error()
				l.r.env.Record("", "Unlock Serverus", "", err)
			}
		})
	}()
}

// Element is the lock screen.
func (l *LockScreen) Element() giode.Element {
	children := []giode.Element{
		theme.Logo(84),
		giode.Text("Serverus is locked", theme.Title.With(giode.Styles{FontSize: theme.Text2XL})),
		giode.Text("Unlock with your fingerprint, face or device PIN.", theme.Caption),
	}
	if l.asking {
		children = append(children, giode.Spinner(giode.Styles{Width: 22, Height: 22, Color: theme.Primary}))
	} else {
		children = append(children, l.unlock)
	}
	if l.message != "" {
		children = append(children, giode.Text(l.message, theme.Caption.With(giode.Styles{Color: theme.Warning})))
	}
	return giode.Box(giode.Styles{Width: -1, Height: -1, FlexGrow: 1, Background: theme.Background, Align: giode.AlignCenter, Justify: giode.JustifyCenter, FlexDirection: giode.FlexDirectionColumn, Gap: theme.Space4}, children...)
}
