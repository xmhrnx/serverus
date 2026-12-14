package widgets

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/iconbutton"
	"github.com/xmhrnx/giode/v2/ui/components/tooltip"
)

// ToolButton is a compact icon button with a tooltip, for toolbars.
type ToolButton struct {
	btn  *iconbutton.Button
	tip  *tooltip.Tooltip
	icon string
	tint giode.Color
}

// SetTooltip replaces the tooltip text.
func (t *ToolButton) SetTooltip(s string) { t.tip.SetContent(s) }

// Click runs the button's action.
func (t *ToolButton) Click() { t.btn.Click() }
