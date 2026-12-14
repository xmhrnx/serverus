package dialogs

import (
	"github.com/xmhrnx/giode/v2"
)

// AccentPicker chooses a server's avatar color from domain.Accents.
type AccentPicker struct {
	value  string
	swatch []*giode.PressableElement
}

// Value is the chosen color.
func (a *AccentPicker) Value() string { return a.value }

// Set selects c.
func (a *AccentPicker) Set(c string) { a.value = c }
