package scenes

import (
	"image"
	"math"

	"gioui.org/f32"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// spriteRatio is the sprites' width over their height.
const spriteRatio = 300.0 / 420.0

// sprite draws img standing on the bottom of the canvas, height h tall,
// centered on x; flip mirrors it to face left.
func sprite(p *giode.Painter, img image.Image, x, h float32, flip bool) {
	if img == nil {
		return
	}
	w := h * spriteRatio
	y := p.Height() - h + 2
	if !flip {
		p.Image(img, x-w/2, y, w, h)
		return
	}
	p.Transform(giode.Affine{}.Scale(pt(x, 0), pt(-1, 1)), func(p *giode.Painter) {
		p.Image(img, x-w/2, y, w, h)
	})
}

// wandTip is where the casting sprite's wand ends, for a sprite drawn
// by sprite at x, height h, unflipped.
func wandTip(p *giode.Painter, x, h float32) (float32, float32) {
	w := h * spriteRatio
	return x - w/2 + w*292/300, p.Height() - h + 2 + h*41/420
}

// backdrop fills the canvas with a vertical gradient.
func backdrop(p *giode.Painter, top, bottom giode.Color) {
	r := p.Path()
	r.MoveTo(0, 0)
	r.LineTo(p.Width(), 0)
	r.LineTo(p.Width(), p.Height())
	r.LineTo(0, p.Height())
	r.Close()
	r.FillGradient(giode.NewLinearGradient(0, 0, 0, p.Height(),
		giode.ColorStop{Offset: 0, Color: top}, giode.ColorStop{Offset: 1, Color: bottom}))
}

// stars scatters twinkling stars over the top of a night sky between
// x0 and x1.
func stars(p *giode.Painter, x0, x1 float32, t float64) {
	for i := 0; i < 18; i++ {
		fx := float32(math.Mod(float64(i)*0.6180339887, 1))
		fy := float32(math.Mod(float64(i)*0.4142135623, 1))
		a := 0.35 + 0.35*math.Sin(t*2+float64(i))
		p.Layer(giode.LayerStyle{Opacity: float32(a)}, func(p *giode.Painter) {
			p.Circle(x0+fx*(x1-x0), fy*p.Height()*0.55, 1.2, "#ffffff")
		})
	}
}

// typed is the first part of s someone typing since start would have
// written by t, at 30 characters a second.
func typed(s string, t, start float64) string {
	if t < start {
		return ""
	}
	r := []rune(s)
	n := int((t - start) * 30)
	if n >= len(r) {
		return s
	}
	return string(r[:n])
}

// bubble draws a speech bubble holding text with its top left corner at
// (x, y), at most maxW wide, its tail pointing down toward tailX.
func bubble(p *giode.Painter, x, y, maxW, tailX float32, text string, mono bool) {
	if text == "" {
		return
	}
	st := giode.Styles{FontSize: 12, Color: "#15181c", FontWeight: giode.FontWeightSemiBold, MaxWidth: properties.MaxWidth(maxW - 20), LineHeight: 16}
	if mono {
		st.FontFamily = "JetBrains Mono NL"
	}
	tw, th := p.MeasureText(text, st)
	w, h := tw+20, th+14
	p.Rect(x, y, w, h, 10, "#f4f1e8")
	tail := p.Path()
	tx := min(max(tailX, x+14), x+w-14)
	tail.MoveTo(tx-7, y+h-1)
	tail.LineTo(tx+7, y+h-1)
	tail.LineTo(tx+2, y+h+9)
	tail.Close()
	tail.Fill("#f4f1e8")
	p.Text(x+10, y+7, text, giode.TextAnchorTopLeft, st)
}

// ease is a smooth step from 0 to 1 as t goes from a to b.
func ease(t, a, b float64) float32 {
	if t <= a {
		return 0
	}
	if t >= b {
		return 1
	}
	x := (t - a) / (b - a)
	return float32(x * x * (3 - 2*x))
}

func pt(x, y float32) f32.Point { return f32.Pt(x, y) }
