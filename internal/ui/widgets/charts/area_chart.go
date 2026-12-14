package charts

import (
	"github.com/xmhrnx/giode/v2"
)

// Series is one line of an Area.
type Series struct {
	Values []float64
	Color  giode.Color
	// Fill shades the area under the line.
	Fill bool
}
