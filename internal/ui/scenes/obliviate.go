package scenes

import (
	"math"

	"github.com/xmhrnx/giode/v2"
)

// obliviate: while files are deleted, Serverus makes the server forget
// them; they fade into sparks.
func obliviate(p *giode.Painter, t float64) {
	t = math.Mod(t, 6)
	w, h := p.Width(), p.Height()
	backdrop(p, "#1f2430", "#0b0d12")
	sh := h * 0.82
	sx := w * 0.22
	sprite(p, art.cast, sx, sh, false)
	fade := 1 - ease(t, 1.4, 3.4)
	for i := 0; i < 3; i++ {
		x := w*0.55 + float32(i)*w*0.12
		y := h*0.55 - float32(i%2)*14 - (1-fade)*20
		p.Layer(giode.LayerStyle{Opacity: fade}, func(p *giode.Painter) {
			p.Rect(x, y, 24, 30, 3, "#f4f1e8")
			p.Line(x+5, y+10, x+19, y+10, 1, "#9a948a")
			p.Line(x+5, y+16, x+19, y+16, 1, "#9a948a")
		})
		for j := 0; j < 5; j++ {
			a := float64(i*5+j) + t*2
			p.Layer(giode.LayerStyle{Opacity: (1 - fade) * float32(0.5+0.5*math.Sin(a))}, func(p *giode.Painter) {
				p.Circle(x+12+float32(math.Cos(a))*18*(1-fade), y+15-float32(j)*6*(1-fade), 1.5, "#c9d8ff")
			})
		}
	}
	bubble(p, 10, 10, w*0.6, sx, typed("Obliviate.", t, 0.5), false)
}
