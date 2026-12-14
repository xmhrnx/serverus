package widgets

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/ui/theme"
)

// ButtonKind is a button's emphasis.
type ButtonKind int

const (
	// Primary is the main action of a view.
	Primary ButtonKind = iota
	// Secondary is an outlined companion action.
	Secondary
	// Ghost is a quiet action that only shows its label.
	Ghost
	// Danger is a destructive action.
	Danger
)

var buttonBase = giode.Styles{
	BorderRadius: theme.RadiusMd,
	Padding:      giode.SymmetricInset(14, 8),
	FontSize:     theme.TextBase,
}
