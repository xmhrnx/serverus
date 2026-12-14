package widgets

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/ui/theme"
)

// fieldStyle is the look of every text field.
var fieldStyle = giode.Styles{
	Background:   theme.Sunken,
	Color:        theme.Text,
	BorderColor:  theme.Border,
	BorderWidth:  1,
	BorderRadius: theme.RadiusMd,
	Padding:      giode.SymmetricInset(12, 9),
	FontSize:     theme.TextBase,
}
