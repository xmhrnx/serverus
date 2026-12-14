package scenes

import (
	"math"

	"github.com/xmhrnx/giode/v2"
)

// classroom: the dungeon classroom. Serverus walks in from the door,
// robes swinging, stops, and lays down the rules.
func classroom(p *giode.Painter, t float64) {
	w, h := p.Width(), p.Height()
	backdrop(p, "#2a332f", "#0c100e")
	// Stone courses on the wall.
	for y := float32(18); y < h*0.7; y += 18 {
		p.Line(0, y, w, y, 1, "#ffffff0d")
	}
	// A shelf of jars, glowing faintly.
	p.Rect(14, h*0.3, w*0.42, 3, 1, "#3b2a1c")
	for i, c := range []giode.Color{"#3fae6c", "#c9a23a", "#5a7bd8", "#3fae6c", "#9b59b6"} {
		x := 24 + float32(i)*w*0.08
		p.Rect(x, h*0.3-16, 12, 16, 3, c+"88")
	}
	// The door he comes through.
	p.Rect(w-62, h*0.18, 48, h*0.82, 6, "#1a120c")
	p.Rect(w-58, h*0.18+4, 40, h*0.82, 4, "#2a1d12")
	// Candles.
	for i, x := range []float32{w * 0.5, w * 0.62} {
		p.Rect(x, h*0.22, 4, 14, 1, "#efe4c8")
		flicker := 2.5 + 0.8*math.Sin(t*9+float64(i)*2)
		p.Layer(giode.LayerStyle{Blur: 3}, func(p *giode.Painter) {
			p.Circle(x+2, h*0.22-3, float32(flicker)+2, "#ffb34788")
		})
		p.Circle(x+2, h*0.22-3, float32(flicker), "#ffd27a")
	}
	// Serverus sweeps in and stops by the desks.
	arrive := ease(t, 0, 2.2)
	x := (w + 60) + (w*0.66-(w+60))*arrive
	frame := 0
	if arrive < 1 {
		frame = int(t*4) % 2
	}
	sprite(p, art.walk[frame], x, h*0.82, false)
	// Desks in front.
	for _, dx := range []float32{0.06, 0.3} {
		p.Rect(w*dx, h-26, w*0.2, 10, 3, "#3b2a1c")
		p.Rect(w*dx+6, h-16, 6, 16, 1, "#2a1d12")
		p.Rect(w*dx+w*0.2-12, h-16, 6, 16, 1, "#2a1d12")
	}
	line := "There will be no foolish typing or silly commands on this server."
	bubble(p, 12, 12, w*0.56, x-20, typed(line, t, 2.4), false)
}
