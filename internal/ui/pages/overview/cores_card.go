package overview

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/ui/theme"
)

// coreColor keeps cores in the primary color until they run hot.
func coreColor(p float64) giode.Color {
	if p >= 75 {
		return theme.Level(p)
	}
	return theme.Primary
}
