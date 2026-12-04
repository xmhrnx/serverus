package dialogs

import (
	"github.com/xmhrnx/giode"

	"github.com/xmhrnx/serverus/internal/ui/scenes"
	"github.com/xmhrnx/serverus/internal/ui/theme"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

func (c *Confirm) content() giode.Element {
	icon, btn := "circle-alert", c.ok
	if c.req.Destructive {
		icon, btn = "triangle-alert", c.danger
	}
	rows := []giode.Element{}
	if c.req.Scene != nil && !c.muggle() {
		// The scene fills the dialog's width, at the scenes' 9:5.
		rows = append(rows, giode.Box(giode.Styles{Width: -1, BorderRadius: theme.RadiusMd, Overflow: giode.OverflowHidden, Justify: giode.JustifyCenter},
			scenes.Player(*c.req.Scene, c.opened, 380, 211)))
	}
	rows = append(rows, giode.Text(c.req.Message, theme.Body.With(giode.Styles{Color: theme.Muted, LineHeight: 20})))
	body := giode.Stack(giode.Styles{Width: -1, Gap: theme.Space4}, rows...)
	footer := []giode.Element{c.cancel, btn}
	if c.running {
		working := c.req.Working
		if working == "" {
			working = "Working…"
		}
		footer = []giode.Element{giode.Row(giode.Styles{Gap: theme.Space2, Align: giode.AlignCenter},
			giode.Spinner(giode.Styles{Width: 18, Height: 18, Color: theme.Primary}),
			giode.Text(working, theme.Caption))}
	}
	return widgets.DialogFrame(icon, c.req.Title, "", 420, body, footer...)
}

// decline runs the pending request's OnCancel.
func (c *Confirm) decline() {
	if c.pending {
		c.pending = false
		if c.req.OnCancel != nil {
			giode.AfterLayout(c.req.OnCancel)
		}
	}
}
