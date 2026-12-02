package shell

// place is what the window's main area shows.
type place int

const (
	// placeServer is the selected server's workspace.
	placeServer place = iota
	// placeFleet is the overview of every server.
	placeFleet
	// placeActivity is the activity log.
	placeActivity
	// placeSettings is the settings page.
	placeSettings
)

// goTo shows p, closing the phone's server list.
func (r *Root) goTo(p place) { r.place, r.navOn = p, false }
