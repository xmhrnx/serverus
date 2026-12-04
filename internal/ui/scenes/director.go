package scenes

import (
	"sync"
	"time"
)

// delay is how long a wait must last before its scene shows, so quick
// operations don't flash one.
const delay = 900 * time.Millisecond

// play is a scene waiting on something.
type play struct {
	scene     Scene
	began     time.Time
	wait      time.Duration // how long before it shows
	until     time.Time     // when a timed scene ends by itself; zero for none
	ended     bool
	dismissed bool
}

// Director decides which scene shows: the most recent of those still
// waiting, once its wait has lasted a moment, unless Muggle mode is on
// or the user closed it.
type Director struct {
	muggle     func() bool
	invalidate func()

	mu    sync.Mutex
	plays []*play
}

// NewDirector returns a director; muggle reports whether scenes are
// off, invalidate requests a redraw from any goroutine.
func NewDirector(muggle func() bool, invalidate func()) *Director {
	return &Director{muggle: muggle, invalidate: invalidate}
}

// Begin starts waiting with scene and returns the function that ends
// the wait. It's safe from any goroutine, and end may be called more
// than once.
func (d *Director) Begin(scene Scene) (end func()) {
	pl := &play{scene: scene, began: time.Now(), wait: delay}
	d.mu.Lock()
	d.plays = append(d.plays, pl)
	d.mu.Unlock()
	go func() {
		time.Sleep(delay)
		d.invalidate()
	}()
	return func() {
		d.mu.Lock()
		pl.ended = true
		d.mu.Unlock()
		d.invalidate()
	}
}

// Show plays scene at once for d, unless the user closes it first.
func (d *Director) Show(scene Scene, dur time.Duration) {
	now := time.Now()
	d.mu.Lock()
	d.plays = append(d.plays, &play{scene: scene, began: now, until: now.Add(dur)})
	d.mu.Unlock()
	d.invalidate()
	go func() {
		time.Sleep(dur)
		d.invalidate()
	}()
}

// Muggle reports whether Muggle mode turns the scenes off.
func (d *Director) Muggle() bool { return d.muggle() }

// While shows scene as long as waiting reports true, checking it a few
// times a second.
func (d *Director) While(scene Scene, waiting func() bool) {
	end := d.Begin(scene)
	go func() {
		for waiting() {
			time.Sleep(250 * time.Millisecond)
		}
		end()
	}()
}

// current is the scene to show and how long it has played, if any.
func (d *Director) current() (*play, float64, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	live := d.plays[:0]
	now := time.Now()
	for _, pl := range d.plays {
		if !pl.until.IsZero() && now.After(pl.until) {
			pl.ended = true
		}
		if !pl.ended {
			live = append(live, pl)
		}
	}
	d.plays = live
	if d.muggle() {
		return nil, 0, false
	}
	for i := len(live) - 1; i >= 0; i-- {
		pl := live[i]
		if pl.dismissed {
			continue
		}
		since := time.Since(pl.began)
		if since < pl.wait {
			continue
		}
		return pl, (since - pl.wait).Seconds(), true
	}
	return nil, 0, false
}

// dismiss hides pl until its wait ends.
func (d *Director) dismiss(pl *play) {
	d.mu.Lock()
	pl.dismissed = true
	d.mu.Unlock()
}
