package overview

import (
	"errors"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/ops"
)

// ServicesCard counts the services and lists the failed ones.
type ServicesCard struct {
	data *live[[]ops.Service]
	open *giode.ButtonElement
}

// Available reports whether the server has services Serverus can list.
func (c *ServicesCard) Available() bool {
	_, _, err := c.data.get()
	return !errors.Is(err, ops.ErrNoSystemd)
}
