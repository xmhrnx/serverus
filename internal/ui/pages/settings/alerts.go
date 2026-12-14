package settings

import (
	"github.com/xmhrnx/giode/v2/ui/components/dropdown"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"
)

var (
	percentLimits = []int{0, 70, 80, 85, 90, 95}
	heatLimits    = []int{0, 60, 70, 75, 80, 85, 90}
)

// alertControls set the alert limits.
type alertControls struct {
	on                       *toggle.Switch
	cpu, memory, disk, temps *dropdown.Select
}
