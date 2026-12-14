package dashboard

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

var sizes = []struct {
	size  domain.CardSize
	label string
	name  string
}{
	{domain.CardSmall, "S", "Small"},
	{domain.CardMedium, "M", "Half width"},
	{domain.CardLarge, "L", "Full width"},
	{domain.CardFill, "F", "Fill the rest of the row"},
}

// cardKind is the payload of a dragged card.
type cardKind string

// controls are one card's edit actions: width and remove, and the drag
// that moves it.
type controls struct {
	kind   string
	drop   *widgets.ToolButton
	sizes  []*giode.PressableElement
	drag   *giode.DraggableElement
	target *giode.DropTargetElement
	// frame is the card in its edit frame, drawn by drag this frame.
	frame giode.Element
}

func (b *Board) sizeOf(kind string) domain.CardSize {
	for _, c := range b.Cards() {
		if c.Kind == kind {
			return c.Size
		}
	}
	return ""
}
