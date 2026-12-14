package widgets

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/ui/theme"
)

// flushBase is a card without padding, for content that runs to its
// edges: tables, lists, terminals.
var flushBase = giode.Styles{
	FlexDirection: giode.FlexDirectionColumn,
	Background:    theme.Raised,
	BorderColor:   theme.SubtleBorder,
	BorderWidth:   1,
	BorderRadius:  theme.RadiusLg,
	Overflow:      giode.OverflowHidden,
}
