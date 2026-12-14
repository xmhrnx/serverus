package scenes

import (
	"math"

	"github.com/xmhrnx/giode/v2"
)

// towerLoop is how long the tower scene runs before it plays again.
const towerLoop = 8.0

// tower: side by side on the tower top at night, the old wizard pleads
// and Serverus, wand raised, has the last word.
func tower(p *giode.Painter, t float64) {
	t = math.Mod(t, towerLoop)
	w, h := p.Width(), p.Height()
	half := w / 2
	backdrop(p, "#0b1022", "#1d1530")
	stars(p, 0, w, t)
	// The battlements.
	for x := float32(0); x < w; x += 28 {
		p.Rect(x, h-18, 18, 18, 0, "#141018")
	}
	p.Line(half, 10, half, h-10, 1, "#ffffff22")
	sh := h * 0.82
	sx, wx := half*0.5, half+half*0.5
	sprite(p, art.cast, sx, sh, false)
	sprite(p, art.wizard, wx, sh, true)
	// The wand's tip glows, and at the end the green light crosses.
	tx, ty := wandTip(p, sx, sh)
	pulse := float32(3 + 1.5*math.Sin(t*6))
	p.Layer(giode.LayerStyle{Blur: 4}, func(p *giode.Painter) { p.Circle(tx, ty, pulse+4, "#36ff8a88") })
	p.Circle(tx, ty, pulse, "#b8ffd2")
	if beam := ease(t, 4.2, 4.6); beam > 0 {
		ex, ey := tx+(wx-tx)*beam, ty+(h*0.45-ty)*beam
		p.Line(tx, ty, ex, ey, 4, "#36ff8a")
		flash := 1 - ease(t, 4.6, 5.6)
		p.Layer(giode.LayerStyle{Opacity: flash * 0.45}, func(p *giode.Painter) { p.Rect(0, 0, w, h, 0, "#36ff8a") })
	}
	bubble(p, half+10, 10, half-20, wx, typed("Serverus... please.", t, 0.6), false)
	bubble(p, 10, 10, half-20, sx, typed("sudo poweroff", t, 2.4), true)
}
