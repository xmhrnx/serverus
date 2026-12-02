package scenes

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/kit"
	"github.com/xmhrnx/giode/ui/styles/properties"

	"github.com/xmhrnx/serverus/internal/ui/theme"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// Overlay draws the current scene in a small card in the bottom left
// corner of the box it's laid out in, over the app but not in its way.
type Overlay struct {
	d     *Director
	shown *play
	close *widgets.ToolButton
}

// NewOverlay returns the overlay for d.
func NewOverlay(d *Director) *Overlay {
	o := &Overlay{d: d}
	o.close = widgets.NewToolButton("x", "Close", func() {
		if o.shown != nil {
			d.dismiss(o.shown)
		}
	})
	return o
}

// Card is the scene playing in an absolutely positioned card, for a
// box filling the window's content; an empty box when none plays.
func (o *Overlay) Card() giode.Element {
	pl, t, ok := o.d.current()
	o.shown = pl
	if !ok {
		return giode.Box(giode.Styles{Position: giode.PositionAbsolute})
	}
	// Over the content, clear of the sidebar on a wide window.
	w, h, left := float32(360), float32(200), properties.Left(theme.SidebarWidth+theme.Space4)
	if giode.Compact() {
		w, h, left = 300, 168, theme.Space4
	}
	scene := giode.Canvas(giode.Styles{Width: properties.Width(w), Height: properties.Height(h)}, func(p *giode.Painter) {
		pl.scene.Draw(p, t)
		kit.RequestFrame(p.Context())
	})
	card := giode.Box(giode.Styles{
		Position: giode.PositionAbsolute, Left: left, Bottom: theme.Space4,
		BorderRadius: theme.RadiusLg, Overflow: giode.OverflowHidden, BorderWidth: 1, BorderColor: theme.Border,
		BoxShadow: giode.BoxShadow{Y: 10, Blur: 30, Color: "#00000090"},
	},
		scene,
		giode.Box(giode.Styles{Position: giode.PositionAbsolute, Top: 4, Right: 4, Background: "#00000066", BorderRadius: theme.RadiusMd}, o.close),
	)
	return card
}
