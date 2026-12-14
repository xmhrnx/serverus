package recording

import (
	"bufio"
	"encoding/json"
	"errors"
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
	if _, err := sh.Write([]byte("secret password\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadAll(sh); err != nil {
		t.Fatal(err)
	}
	if err := sh.Close(); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(rec.Path, ".cast") || strings.Contains(rec.Path, "web/prod") {
		t.Fatalf("path %s", rec.Path)
	}
	f, err := os.Open(rec.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	var lines []string
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	var header map[string]any
	if len(lines) != 2 || json.Unmarshal([]byte(lines[0]), &header) != nil || header["version"].(float64) != 2 || header["width"].(float64) != 80 {
		t.Fatalf("%q", lines)
	}
	if !strings.Contains(lines[1], `"o","hello\r\n"`) || strings.Contains(strings.Join(lines, ""), "secret") {
		t.Fatalf("events %q", lines[1:])
	}
}

func TestRecordingPreservesSplitCharacters(t *testing.T) {
	rec, err := New(t.TempDir(), "web", 80, 24)
	if err != nil {
		t.Fatal(err)
	}
	const text = "A⛁🌍B"
	sh := Wrap(&fakeShell{Reader: strings.NewReader(text)}, rec)
	buf := make([]byte, 1)
	for {
		_, err := sh.Read(buf)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := sh.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(rec.Path)
	if err != nil {
		t.Fatal(err)
	}
	var got strings.Builder
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		var event []any
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatal(err)
		}
		got.WriteString(event[2].(string))
	}
	if got.String() != text {
		t.Fatalf("recorded %q, want %q", got.String(), text)
	}
}

func TestRecorderWriteFailureIsReportedAtClose(t *testing.T) {
	readOnly, err := os.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	sh := Wrap(&fakeShell{Reader: strings.NewReader("hello")}, &Recorder{f: readOnly})
	if got, err := io.ReadAll(sh); err != nil || string(got) != "hello" {
		t.Fatalf("shell output %q (%v)", got, err)
	}
	if err := sh.Close(); err == nil {
		t.Fatal("missing recording error")
	}
}

func TestConcurrentRecordingsHaveDistinctPaths(t *testing.T) {
	dir := t.TempDir()
	first, err := New(dir, "web", 80, 24)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := New(dir, "web", 80, 24)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if first.Path == second.Path {
		t.Fatal("two sessions share a recording")
	}
}
