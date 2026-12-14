package dialogs

import (
	"github.com/xmhrnx/giode/v2"
)

// decline runs the pending request's OnCancel.
func (c *Confirm) decline() {
	if c.pending {
		c.pending = false
		if c.req.OnCancel != nil {
			giode.AfterLayout(c.req.OnCancel)
		}
	}
}
