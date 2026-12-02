package shell

import (
	"github.com/xmhrnx/giode"

	"github.com/xmhrnx/serverus/internal/ui/theme"
)

// navItem is an entry at the top of the sidebar, highlighted while its
// page shows.
func navItem(icon, label, describe string, on func() bool, open func()) *giode.PressableElement {
	return giode.Pressable(func(ps giode.PressState) giode.Element {
		bg, tint := giode.Color("transparent"), theme.Muted
		switch {
		case on():
			bg, tint = theme.SelectedFill, theme.Primary
		case ps.Hovered:
			bg = theme.HoverFill
		}
		return giode.Row(giode.Styles{Width: -1, Gap: 10, Align: giode.AlignCenter, Padding: giode.SymmetricInset(12, 9), BorderRadius: theme.RadiusMd, Background: bg},
			theme.Icon(icon, 16, tint),
			giode.Text(label, giode.Styles{Color: theme.Text, FontSize: theme.TextBase, FontWeight: giode.FontWeightMedium}),
		)
	}).Label(describe).OnClick(func(giode.ClickEvent) { open() })
}
