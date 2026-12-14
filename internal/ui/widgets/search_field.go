package widgets

import (
	"github.com/xmhrnx/giode/v2/ui/components/input"
)

// SearchField is a filter box with a magnifier icon.
type SearchField struct {
	field *input.Input
}

// Text is what the user typed.
func (s *SearchField) Text() string { return s.field.Text() }

// Clear empties the field.
func (s *SearchField) Clear() { s.field.SetText("") }

// Focus gives the field the keyboard.
func (s *SearchField) Focus() { s.field.Focus() }
