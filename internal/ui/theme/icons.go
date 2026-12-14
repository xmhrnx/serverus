package theme

import (
	"io/fs"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/icon"
)

// LoadIcons registers the embedded Lucide icons by file name
// ("icons/server.svg" is "server").
func LoadIcons(fsys fs.FS) error {
	return giode.RegisterIconsFS(fsys, "icons")
}

// IconSource returns a registered icon as an icon.Source, for menus.
func IconSource(name string) icon.Source {
	src, _ := icon.Lookup(name)
	return src
}
