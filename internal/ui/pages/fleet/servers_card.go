package fleet

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/ui/env"
)

// ServersCard shows every server as a tile: its status and, while
// connected, its CPU, memory and disk with a CPU sparkline. A tile
// opens the server; one that's down offers to connect.
type ServersCard struct {
	env      *env.Env
	open     func(domain.Server)
	tiles    *giode.KeyedCache[string, *giode.PressableElement]
	connects *giode.KeyedCache[string, *giode.ButtonElement]
	current  map[string]row
}

// NewServersCard returns the card; open shows a server's workspace.
func NewServersCard(e *env.Env, open func(domain.Server)) *ServersCard {
	return &ServersCard{
		env: e, open: open,
		tiles:    giode.NewKeyedCache[string, *giode.PressableElement](),
		connects: giode.NewKeyedCache[string, *giode.ButtonElement](),
		current:  map[string]row{},
	}
}
