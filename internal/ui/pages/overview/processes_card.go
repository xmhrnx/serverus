package overview

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/ops"
)

// processesShown is how many of the busiest processes the card lists.
const processesShown = 6

// ProcessesCard lists the busiest processes, refreshed every few
// seconds, with a link to the full list.
type ProcessesCard struct {
	data *live[[]ops.Process]
	open *giode.ButtonElement
}
