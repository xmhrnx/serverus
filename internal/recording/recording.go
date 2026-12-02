// Package recording records terminal sessions as asciicast v2 files
// (.cast), the format asciinema plays back: what the server printed,
// with timing, never what was typed, so passwords typed at prompts
// aren't kept.
package recording

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	"github.com/xmhrnx/serverus/internal/transport"
)

// Recorder writes one session's output.
type Recorder struct {
	mu    sync.Mutex
	f     *os.File
	start time.Time
	Path  string
}

var unsafe = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// New starts a recording in dir for a session on server, cols × rows.
func New(dir, server string, cols, rows int) (*Recorder, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	now := time.Now()
	name := fmt.Sprintf("%s-%s.cast", unsafe.ReplaceAllString(server, "_"), now.Format("2006-01-02-150405"))
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	header := map[string]any{"version": 2, "width": cols, "height": rows, "timestamp": now.Unix(), "title": server}
	if err := json.NewEncoder(f).Encode(header); err != nil {
		f.Close()
		return nil, err
	}
	return &Recorder{f: f, start: now, Path: f.Name()}, nil
}

// output records what the server printed.
func (r *Recorder) output(p []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.f == nil {
		return
	}
	event := []any{time.Since(r.start).Seconds(), "o", string(p)}
	_ = json.NewEncoder(r.f).Encode(event)
}

// Close ends the recording.
func (r *Recorder) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.f == nil {
		return nil
	}
	err := r.f.Close()
	r.f = nil
	return err
}

// shell is a transport.Shell whose output is also recorded.
type shell struct {
	transport.Shell
	rec *Recorder
}

// Wrap returns sh recording its output into rec; closing it closes rec.
func Wrap(sh transport.Shell, rec *Recorder) transport.Shell { return &shell{Shell: sh, rec: rec} }

func (s *shell) Read(p []byte) (int, error) {
	n, err := s.Shell.Read(p)
	if n > 0 {
		s.rec.output(p[:n])
	}
	return n, err
}

func (s *shell) Close() error {
	err := s.Shell.Close()
	_ = s.rec.Close()
	return err
}
