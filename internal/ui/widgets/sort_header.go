package widgets

import (
	"github.com/xmhrnx/giode/v2"
)

// SortHeader is a sortable column title: clicking sorts by it, again
// reverses the order.
type SortHeader struct {
	label   string
	col     int
	width   int // 0 grows
	current func() (int, bool)
	press   *giode.PressableElement
}
