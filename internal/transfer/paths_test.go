package transfer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xmhrnx/serverus/internal/transport"
	"github.com/xmhrnx/serverus/internal/transport/local"
)

type listing struct {
	transport.FileSystem
	entry transport.FileInfo
}

func (l listing) ReadDir(string) ([]transport.FileInfo, error) {
	return []transport.FileInfo{l.entry}, nil
}

func TestDownloadRejectsInvalidEntries(t *testing.T) {
	dest := t.TempDir()
	for _, name := range []string{"", ".", "..", "../outside", "/absolute", "nested/file", `..\outside`, "a\x00b", "a\r\nb"} {
		q := NewQueue(1, nil)
		fs := listing{FileSystem: local.Open(), entry: transport.FileInfo{Name: name}}
		dir := transport.FileInfo{Name: "folder", IsDir: true}
		if err := q.DownloadPath("id", fs, dir, "/folder", dest); err == nil || len(q.Jobs()) != 0 {
			t.Errorf("accepted remote name %q", name)
		}
	}
}

func TestDownloadRefusesEscapingSymlink(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("unchanged"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Skipf("cannot create symbolic link: %v", err)
	}
	src := filepath.Join(t.TempDir(), "src")
	if err := os.WriteFile(src, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	q := NewQueue(1, nil)
	if err := q.DownloadPath("id", local.Open(), transport.FileInfo{Name: "link"}, filepath.ToSlash(src), dir); err != nil {
		t.Fatal(err)
	}
	waitIdle(t, q)
	if st := q.Jobs()[0].Status(); st.State != Failed {
		t.Errorf("unexpected status: %+v", st)
	}
	if got, err := os.ReadFile(outside); err != nil || string(got) != "unchanged" {
		t.Errorf("outside file = %q, %v", got, err)
	}
}

func TestUploadStreamRejectsPath(t *testing.T) {
	src := &trackedStream{}
	q := NewQueue(1, nil)
	q.UploadStream("id", local.Open(), src, "../outside", 0, filepath.ToSlash(filepath.Join(t.TempDir(), "folder")), nil)
	waitIdle(t, q)
	if st := q.Jobs()[0].Status(); st.State != Failed || src.closes != 1 {
		t.Errorf("status = %+v, source closed %d times", st, src.closes)
	}
}

func TestUploadFolderSkipsLinks(t *testing.T) {
	dir := t.TempDir()
	if err := os.Symlink(filepath.Join(t.TempDir(), "outside"), filepath.Join(dir, "link")); err != nil {
		t.Skipf("cannot create symbolic link: %v", err)
	}
	q := NewQueue(1, nil)
	if err := q.UploadPath("id", local.Open(), dir, filepath.ToSlash(t.TempDir()), nil); err != nil {
		t.Fatal(err)
	}
	if len(q.Jobs()) != 0 {
		t.Error("queued symbolic link during folder upload")
	}
}
