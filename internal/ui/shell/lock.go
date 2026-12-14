package shell

import (
	"context"
	"errors"
	"runtime"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/biometric"
)

// LockScreen covers the window until the device's biometric check (or
// its PIN or password) passes.
type LockScreen struct {
	r       *Root
	unlock  *giode.ButtonElement
	asking  bool
	message string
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
