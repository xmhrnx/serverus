package shell

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// TransfersPanel lists uploads and downloads with their progress.
type TransfersPanel struct {
	env     *env.Env
	scroll  *scroll.Scroll
	clear   *giode.ButtonElement
	cancels *giode.KeyedCache[int, *widgets.ToolButton]
}
