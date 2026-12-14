package settings

import (
	"github.com/xmhrnx/giode/v2"
)

// swatch is one choice of a Swatches row.
type swatch struct {
	id, name string
	fill     giode.Color
}

// Swatches picks one color from a row of circles.
type Swatches struct {
	options  []swatch
	selected string
	buttons  []*giode.PressableElement
}
