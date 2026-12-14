package scenes

import (
	"math"

	"github.com/xmhrnx/giode/v2"
)

// always: while a server restarts, the old wizard asks, the doe appears
// and Serverus answers.
func always(p *giode.Painter, t float64) {
	w, h := p.Width(), p.Height()
	half := w / 2
	backdrop(p, "#0e1a26", "#06090f")
	stars(p, 0, w, t)
	sh := h * 0.82
	wx, sx := half*0.45, half+half*0.42
	sprite(p, art.wizard, wx, sh, false)
	sprite(p, art.walk[0], sx, sh, true)
	// The doe steps out between them, silver and soft.
	if a := ease(t, 1.6, 3.0); a > 0 {
		bob := float32(math.Sin(t*1.6)) * 3
		dh := h * 0.5
		p.Layer(giode.LayerStyle{Opacity: a * 0.9}, func(p *giode.Painter) {
			p.Image(art.doe, half-dh*spriteRatio*0.4, h-dh-6+bob, dh*spriteRatio, dh)
		})
	}
	bubble(p, 10, 10, half-14, wx, typed("After all this downtime?", t, 0.6), false)
	bubble(p, half+12, 10, half-22, sx, typed("Always.", t, 3.2), false)
}
