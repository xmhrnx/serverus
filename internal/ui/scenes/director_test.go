package scenes

import (
	"testing"
	"time"
)

func TestDirector(t *testing.T) {
	muggle := false
	d := NewDirector(func() bool { return muggle }, func() {})
	end := d.Begin(Classroom)
	if _, _, ok := d.current(); ok {
		t.Fatal("a scene shows before its wait has lasted a moment")
	}
	time.Sleep(delay + 50*time.Millisecond)
	pl, _, ok := d.current()
	if !ok || pl.scene.Name != "classroom" {
		t.Fatal("the scene should show once the wait lasts")
	}
	muggle = true
	if _, _, ok := d.current(); ok {
		t.Fatal("Muggle mode shows no scenes")
	}
	muggle = false
	d.dismiss(pl)
	if _, _, ok := d.current(); ok {
		t.Fatal("a closed scene stays closed")
	}
	end()
	end()
	if len(d.plays) != 1 {
		t.Fatalf("plays %d", len(d.plays))
	}
	d.current()
	if len(d.plays) != 0 {
		t.Fatal("an ended wait is dropped")
	}
}

func TestTyped(t *testing.T) {
	if typed("Always.", 0, 1) != "" || typed("Always.", 1.1, 1) != "Alw" || typed("Always.", 5, 1) != "Always." {
		t.Fatal("typing")
	}
}

func TestShowPlaysAtOnceForItsTime(t *testing.T) {
	d := NewDirector(func() bool { return false }, func() {})
	d.Show(Classroom, 150*time.Millisecond)
	if _, _, ok := d.current(); !ok {
		t.Fatal("a timed scene shows at once")
	}
	time.Sleep(200 * time.Millisecond)
	if _, _, ok := d.current(); ok {
		t.Fatal("a timed scene ends by itself")
	}
}
