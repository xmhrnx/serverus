package recording

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

type fakeShell struct {
	io.Reader
	written strings.Builder
}

func (f *fakeShell) Write(p []byte) (int, error) { return f.written.Write(p) }
func (f *fakeShell) Close() error                { return nil }
func (f *fakeShell) Resize(int, int) error       { return nil }

func TestRecording(t *testing.T) {
	rec, err := New(t.TempDir(), "web/prod", 80, 24)
	if err != nil {
		t.Fatal(err)
	}
	fs := &fakeShell{Reader: strings.NewReader("hello\r\n")}
	sh := Wrap(fs, rec)
	_, _ = sh.Write([]byte("secret password\n")) // typed: not recorded
	_, _ = io.ReadAll(sh)
	_ = sh.Close()
	if !strings.HasSuffix(rec.Path, ".cast") || strings.Contains(rec.Path, "web/prod") {
		t.Fatalf("path %s", rec.Path)
	}
	f, _ := os.Open(rec.Path)
	defer f.Close()
	sc := bufio.NewScanner(f)
	var lines []string
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	var header map[string]any
	if len(lines) != 2 || json.Unmarshal([]byte(lines[0]), &header) != nil || header["version"].(float64) != 2 || header["width"].(float64) != 80 {
		t.Fatalf("%q", lines)
	}
	if !strings.Contains(lines[1], `"o","hello\r\n"`) || strings.Contains(strings.Join(lines, ""), "secret") {
		t.Fatalf("events %q", lines[1:])
	}
}
