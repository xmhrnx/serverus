package scenes

import (
	"time"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/kit"
	"github.com/xmhrnx/giode/ui/styles/properties"
)

// Player draws scene as it is since start, w by h dp, animating.
func Player(scene Scene, start time.Time, w, h float32) giode.Element {
	return giode.Canvas(giode.Styles{Width: properties.Width(w), Height: properties.Height(h)}, func(p *giode.Painter) {
		scene.Draw(p, time.Since(start).Seconds())
		kit.RequestFrame(p.Context())
	})
}
