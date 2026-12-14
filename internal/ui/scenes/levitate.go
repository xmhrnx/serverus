package scenes

import (
	"math"

	"github.com/xmhrnx/giode/v2"
)

// levitateLoop is how long the levitation plays before it starts over.
const levitateLoop = 9.0

// levitate: while files transfer, Serverus floats one across the room,
// and someone off to the side corrects his pronunciation.
func levitate(p *giode.Painter, t float64) {
	t = math.Mod(t, levitateLoop)
	w, h := p.Width(), p.Height()
	backdrop(p, "#2b2416", "#120e08")
	// Floating candles of the great hall.
	for i := 0; i < 7; i++ {
		x := float32(i)*w/7 + 16
		y := h*0.12 + float32(math.Sin(t*1.3+float64(i)))*4
		p.Rect(x, y, 3, 10, 1, "#efe4c8")
		p.Circle(x+1.5, y-3, 2.2, "#ffd27a")
	}
	sh := h * 0.82
	sx := w * 0.2
	sprite(p, art.cast, sx, sh, false)
	tx, ty := wandTip(p, sx, sh)
	// The file rises, swaying on the spell.
	rise := ease(t, 0.8, 3.2)
	fx := w*0.62 + float32(math.Sin(t*2))*8
	fy := h*0.72 - rise*h*0.38 + float32(math.Sin(t*3))*3
	for i := 0; i < 6; i++ {
		a := t*3 + float64(i)
		p.Layer(giode.LayerStyle{Opacity: 0.6}, func(p *giode.Painter) {
			p.Circle(fx+14+float32(math.Cos(a))*24, fy+18+float32(math.Sin(a))*20, 1.6, "#fff3b0")
		})
	}
	if rise > 0 {
		p.Line(tx, ty, fx, fy+18, 1, "#fff3b055")
	}
	page := p.Path()
	page.MoveTo(fx, fy)
	page.LineTo(fx+20, fy)
	page.LineTo(fx+28, fy+8)
	page.LineTo(fx+28, fy+36)
	page.LineTo(fx, fy+36)
	page.Close()
	page.Fill("#f4f1e8")
	for i := float32(0); i < 4; i++ {
		p.Line(fx+5, fy+14+i*5, fx+23, fy+14+i*5, 1, "#9a948a")
	}
	bubble(p, 10, 10, w*0.6, sx, typed("Wingardium Uploadiosa!", t, 0.4), false)
	bubble(p, w*0.46, h*0.6, w*0.5, w, typed("It's up-LOAD-iosa, not upload-i-O-sa.", t, 3.6), false)
}
