package shell

import (
	"sync/atomic"

	"github.com/xmhrnx/serverus/internal/ui/scenes"
)

// levitations counts the transfers scenes playing, at most one.
var levitations atomic.Int32

// watchTransfers plays the levitation scene while transfers run.
func (r *Root) watchTransfers() {
	if r.env.Transfers.Active() == 0 || !levitations.CompareAndSwap(0, 1) {
		return
	}
	q := r.env.Transfers
	r.env.Scenes.While(scenes.Levitate, func() bool {
		if q.Active() > 0 {
			return true
		}
		levitations.Store(0)
		return false
	})
}
