package snippets

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/ui/env"
)

// BroadcastDialog runs a snippet on several servers at once and shows
// each one's result.
type BroadcastDialog struct {
	env     *env.Env
	open    bool
	snippet domain.Snippet
	running bool
	results []*result

	picks   *giode.KeyedCache[string, *checkbox.Checkbox]
	servers []domain.Server
	scroll  *scroll.Scroll
	run     *giode.ButtonElement
	back    *giode.ButtonElement
	close   *giode.ButtonElement
	dialog  *dialog.Dialog
}
