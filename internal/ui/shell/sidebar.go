package shell

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/menu"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// SidebarActions are what the sidebar asks the shell to do.
type SidebarActions struct {
	Select     func(domain.Server)
	Add        func()
	Edit       func(domain.Server)
	Duplicate  func(domain.Server)
	Delete     func(domain.Server)
	Settings   func()
	IsSelected func(id string) bool
	// Overview shows every server's dashboard; OnOverview reports
	// whether it's showing.
	Overview   func()
	OnOverview func() bool
	// Activity shows the activity log; OnActivity reports whether it's
	// showing.
	Activity   func()
	OnActivity func() bool
}

// Sidebar lists the servers, grouped and searchable.
type Sidebar struct {
	env     *env.Env
	actions SidebarActions

	search   *widgets.SearchField
	add      *widgets.ToolButton
	settings *giode.PressableElement
	overview *giode.PressableElement
	activity *giode.PressableElement
	// transfers and themeBtn sit beside Settings at the bottom.
	transfers, themeBtn, lockBtn *widgets.ToolButton
	list                         *scroll.Scroll
	items                        *giode.KeyedCache[string, *giode.PressableElement]
	menu                         *menu.Menu
	target                       domain.Server
}

// SetTools places the transfers and theme buttons beside Settings.
func (s *Sidebar) SetTools(transfers, themeBtn, lockBtn *widgets.ToolButton) {
	s.transfers, s.themeBtn, s.lockBtn = transfers, themeBtn, lockBtn
}

// tools are the buttons beside Settings; lock only with the app lock on.
func (s *Sidebar) tools() []giode.Element {
	out := []giode.Element{s.transfers, s.themeBtn}
	if s.env.Repo.Settings().AppLock {
		out = append(out, s.lockBtn)
	}
	return out
}

// syncTools shows the theme to switch to and whether transfers run.
func (s *Sidebar) syncTools(themeIcon string, transTint giode.Color) {
	if s.themeBtn != nil {
		s.themeBtn.SetIcon(themeIcon)
		s.transfers.Tint(transTint)
	}
}
