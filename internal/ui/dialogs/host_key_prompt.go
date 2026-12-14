package dialogs

import (
	"sync"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"

	"github.com/xmhrnx/serverus/internal/domain"
)

// HostKeyPrompt asks whether to trust a server's host key the first
// time the app connects, and warns loudly when a known key changed.
type HostKeyPrompt struct {
	app  *giode.App
	turn sync.Mutex

	open        bool
	server      domain.Server
	fingerprint string
	changed     bool
	reply       chan bool

	reject *giode.ButtonElement
	trust  *giode.ButtonElement
	danger *giode.ButtonElement
	dialog *dialog.Dialog
}

// TrustHostKey implements transport.HostKeyPrompt. It blocks until the
// user decides.
func (h *HostKeyPrompt) TrustHostKey(s domain.Server, fingerprint string, changed bool) bool {
	h.turn.Lock()
	defer h.turn.Unlock()
	reply := make(chan bool, 1)
	h.app.Post(func() {
		h.server, h.fingerprint, h.changed, h.reply = s, fingerprint, changed, reply
		h.open = true
	})
	return <-reply
}
