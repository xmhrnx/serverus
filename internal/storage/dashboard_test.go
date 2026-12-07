package storage

import (
	"testing"

	"github.com/xmhrnx/serverus/internal/domain"
)

// TestSharedDashboardSplit checks that the overview layout older
// versions shared is copied to every server, each copy changing on its
// own, and that deleting a server deletes its layout.
func TestSharedDashboardSplit(t *testing.T) {
	dir := t.TempDir()
	r, err := OpenRepository(dir)
	if err != nil {
		t.Fatal(err)
	}
	r.SaveServer(domain.Server{ID: "web", Name: "Web", Protocol: domain.ProtocolSSH, Host: "web", Username: "root"})
	s := r.Settings()
	s.Dashboards = map[string][]domain.DashboardCard{domain.DashboardShared: {{Kind: "cpu", Size: domain.CardSmall}}}
	if err := r.SaveSettings(s); err != nil {
		t.Fatal(err)
	}

	r, err = OpenRepository(dir)
	if err != nil {
		t.Fatal(err)
	}
	boards := r.Settings().Dashboards
	if _, ok := boards[domain.DashboardShared]; ok {
		t.Error("the shared layout is still there")
	}
	for _, sv := range r.Servers() {
		if got := boards[domain.ServerDashboard(sv.ID)]; len(got) != 1 || got[0].Kind != "cpu" {
			t.Errorf("%s: %+v, want the shared layout", sv.Name, got)
		}
	}
	boards[domain.ServerDashboard("web")][0].Size = domain.CardLarge
	for _, sv := range r.Servers() {
		if sv.ID != "web" && boards[domain.ServerDashboard(sv.ID)][0].Size != domain.CardSmall {
			t.Error("changing one server's layout changed another's")
		}
	}

	if err := r.DeleteServer("web"); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.Settings().Dashboards[domain.ServerDashboard("web")]; ok {
		t.Error("deleting a server must delete its layout")
	}
}
