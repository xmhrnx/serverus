package fleet

import (
	"github.com/xmhrnx/giode/v2"
)

// entry is one server's value on a ranking.
type entry struct {
	r       row
	value   float64 // what's sorted on
	percent float64 // the bar's fill, 0-100
	label   string  // the value as shown
	detail  string  // optional, under the name
	color   giode.Color
}
