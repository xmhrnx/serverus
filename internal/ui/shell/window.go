package shell

import (
	"gioui.org/layout"
	"github.com/xmhrnx/giode"

	"github.com/xmhrnx/serverus/internal/ui/theme"
)

func (r *Root) main() giode.Element {
	switch r.place {
	case placeSettings:
		return r.settings
	case placeActivity:
		return r.activity
	case placeFleet:
		if len(r.env.Repo.Servers()) > 0 {
			return r.fleet
		}
	}
	if s, ok := r.env.Repo.Server(r.selected); ok {
		return r.view(s)
	}
	return r.welcome
}

// Layout draws the window.
func (r *Root) Layout(gtx layout.Context) layout.Dimensions {
	r.tray.Sync()
	r.registerShortcuts()
	themeIcon, transTint := "moon", theme.Muted
	if theme.IsDark() {
		themeIcon = "sun"
	}
	if r.env.Transfers.Active() > 0 {
		transTint = theme.Primary
	}
	r.themeBtn.SetIcon(themeIcon)
	r.transBtn.Tint(transTint)
	r.sidebar.syncTools(themeIcon, transTint)
	r.watchTransfers()
	if r.locked {
		return giode.Stack(giode.Styles{Width: -1, Height: -1, Background: theme.Background}, r.lock.Element(), r.env.Toasts).Layout(gtx)
	}
	children := []giode.Element{}
	children = append(children,
		// The scenes play in a corner of the window's content.
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1, Height: -1},
			giode.Responsive(
				giode.Breakpoint{MaxWidth: 820, Name: "compact", View: r.compact},
				giode.Breakpoint{View: r.wide},
			),
			r.scenes.Card(),
		),
		r.nav, r.drawer, r.editor, r.confirm, r.prompts.Secret, r.prompts.HostKey, r.env.Toasts,
	)
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Background: theme.Background}, children...).Layout(gtx)
}
