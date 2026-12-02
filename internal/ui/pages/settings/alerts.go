package settings

import (
	"fmt"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/dropdown"
	"github.com/xmhrnx/giode/ui/components/toggle"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/ui/theme"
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

func (p *Page) newAlertControls(s domain.Settings) *alertControls {
	a := *s.Normalized().Alerts
	set := func(fn func(*domain.Alerts)) {
		p.update(func(s *domain.Settings) {
			cur := *s.Normalized().Alerts
			fn(&cur)
			s.Alerts = &cur
		})
	}
	percent := func(v int) string {
		if v == 0 {
			return "Off"
		}
		return fmt.Sprintf("Above %d%%", v)
	}
	heat := func(v int) string {
		if v == 0 {
			return "Off"
		}
		return fmt.Sprintf("Above %d°C", v)
	}
	c := &alertControls{}
	c.on = giode.Input.Switch("Notify me when a server is busy, full or hot", giode.Styles{Color: theme.Text, FontSize: theme.TextBase})
	c.on.SetChecked(a.Enabled)
	c.on.OnChange(func(v bool) { set(func(a *domain.Alerts) { a.Enabled = v }) })
	c.cpu = selectOf(percentLimits, int(a.CPU), percent).OnChange(func(i int) { set(func(a *domain.Alerts) { a.CPU = float64(percentLimits[i]) }) })
	c.memory = selectOf(percentLimits, int(a.Memory), percent).OnChange(func(i int) { set(func(a *domain.Alerts) { a.Memory = float64(percentLimits[i]) }) })
	c.disk = selectOf(percentLimits, int(a.Disk), percent).OnChange(func(i int) { set(func(a *domain.Alerts) { a.Disk = float64(percentLimits[i]) }) })
	c.temps = selectOf(heatLimits, int(a.Temperature), heat).OnChange(func(i int) { set(func(a *domain.Alerts) { a.Temperature = float64(heatLimits[i]) }) })
	return c
}

// section lays the controls out; the limits show while alerts are on.
func (c *alertControls) section() giode.Element {
	rows := []giode.Element{c.on}
	if c.on.Checked() {
		rows = append(rows,
			row("CPU", "Past the limit for two readings in a row", c.cpu),
			row("Memory", "", c.memory),
			row("Any disk", "", c.disk),
			row("Hottest sensor", "", c.temps),
			giode.Text("A notification when Serverus is in the background, a message when it's in front, and a line in Activity. Said once, and again after the reading comes back down.", theme.Caption.With(giode.Styles{LineHeight: 18})))
	}
	return section("bell-ring", "Alerts", rows...)
}
