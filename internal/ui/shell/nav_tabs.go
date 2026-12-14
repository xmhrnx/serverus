package shell

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
)

// NavTabs is the row of page tabs under the server's header.
type NavTabs struct {
	scroll *scroll.Scroll
	items  map[PageKind]*giode.PressableElement
	active func() PageKind
	choose func(PageKind)
	specs  []pageSpec
}

// SetPages sets which tabs show.
func (n *NavTabs) SetPages(specs []pageSpec) { n.specs = specs }
