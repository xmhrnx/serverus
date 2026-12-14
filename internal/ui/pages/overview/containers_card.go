package overview

import (
	"errors"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/ops"
)

// ContainersCard lists Docker containers, running first.
type ContainersCard struct {
	data *live[[]ops.Container]
	open *giode.ButtonElement
}

// Available reports whether the server has Docker.
func (c *ContainersCard) Available() bool {
	_, _, err := c.data.get()
	return !errors.Is(err, ops.ErrNoDocker)
}
