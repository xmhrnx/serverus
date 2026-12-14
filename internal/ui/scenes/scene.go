package scenes

import "github.com/xmhrnx/giode/v2"

// Scene is a short animation; Draw paints it t seconds after it began.
type Scene struct {
	Name string
	Draw func(p *giode.Painter, t float64)
}

// The scenes, and what they wait on.
var (
	// Classroom: Serverus sweeps into the dungeon while a new server
	// connects.
	Classroom = Scene{Name: "classroom", Draw: classroom}
	// Tower: Serverus and the old wizard on the tower while a server
	// shuts down.
	Tower = Scene{Name: "tower", Draw: tower}
	// Always: the doe, while a server restarts.
	Always = Scene{Name: "always", Draw: always}
	// Levitate: a file floating up while transfers run.
	Levitate = Scene{Name: "levitate", Draw: levitate}
	// Obliviate: files forgotten while they're deleted.
	Obliviate = Scene{Name: "obliviate", Draw: obliviate}
)
