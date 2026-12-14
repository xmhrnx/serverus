package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xmhrnx/serverus/internal/domain"
)

func TestFailedDeleteKeepsPreviousWorkspace(t *testing.T) {
	dir := t.TempDir()
	r, err := OpenRepository(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.SaveServer(domain.Server{ID: "web"}); err != nil {
		t.Fatal(err)
	}
	if err := r.SaveTunnel(domain.Tunnel{ID: "db", ServerID: "web"}); err != nil {
		t.Fatal(err)
	}
	changes := 0
	r.OnChange(func() { changes++ })

	// A directory in place of the file makes the final rename fail on any OS.
	path := r.path
	r.path = dir
	if err := r.DeleteServer("web"); err == nil {
		t.Fatal("expected save error")
	}
	if changes != 0 {
		t.Fatal("notified listeners for a failed save")
	}
	if _, ok := r.Server("web"); !ok || len(r.Tunnels("web")) != 1 {
		t.Fatal("failed delete changed the in-memory workspace")
	}

	r.path = path
	if err := r.SaveSnippet(domain.Snippet{ID: "disk"}); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenRepository(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := reopened.Server("web"); !ok || len(reopened.Tunnels("web")) != 1 {
		t.Fatal("a later save persisted a failed delete")
	}
}

func TestUnsupportedWorkspaceIsPreserved(t *testing.T) {
	for _, data := range []string{"null", `{"version":99}`} {
		dir := t.TempDir()
		path := filepath.Join(dir, "workspace.json")
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenRepository(dir); err == nil {
			t.Fatalf("accepted unsupported workspace %s", data)
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != data {
			t.Fatalf("workspace changed to %s (%v)", got, err)
		}
	}
}

func TestTrustPreservesFileOnScanFailure(t *testing.T) {
	hosts := OpenKnownHosts(t.TempDir())
	data := strings.Repeat("#", 128*1024) + "\n# other entries\n"
	if err := os.WriteFile(hosts.path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := hosts.Trust("web:22", newKey(t)); err == nil {
		t.Fatal("expected scan error")
	}
	if got, err := os.ReadFile(hosts.path); err != nil || string(got) != data {
		t.Fatalf("known hosts file not preserved (%v)", err)
	}
}
