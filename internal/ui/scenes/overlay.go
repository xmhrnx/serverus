package scenes

import (
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// Overlay draws the current scene in a small card in the bottom left
// corner of the box it's laid out in, over the app but not in its way.
type Overlay struct {
	d     *Director
	shown *play
	close *widgets.ToolButton
}
