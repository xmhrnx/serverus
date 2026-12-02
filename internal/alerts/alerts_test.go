package alerts

import (
	"testing"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/monitor"
)

func TestWatch(t *testing.T) {
	w := New()
	lim := domain.DefaultAlerts()
	busy := monitor.Snapshot{CPUPercent: 97}
	if a := w.Check("web", busy, lim); len(a) != 0 {
		t.Fatal("one sample past the limit isn't enough")
	}
	a := w.Check("web", busy, lim)
	if len(a) != 1 || a[0].Title != "web: CPU" {
		t.Fatalf("%+v", a)
	}
	if a := w.Check("web", busy, lim); len(a) != 0 {
		t.Fatal("said once")
	}
	w.Check("web", monitor.Snapshot{CPUPercent: 88}, lim) // near the limit: not recovered
	w.Check("web", busy, lim)
	if a := w.Check("web", busy, lim); len(a) != 0 {
		t.Fatal("hovering at the limit doesn't alert again")
	}
	w.Check("web", monitor.Snapshot{CPUPercent: 20}, lim)
	w.Check("web", busy, lim)
	if a := w.Check("web", busy, lim); len(a) != 1 {
		t.Fatal("after recovering, it alerts again")
	}
	lim.Enabled = false
	if a := New().Check("web", busy, lim); a != nil {
		t.Fatal("off")
	}
}
