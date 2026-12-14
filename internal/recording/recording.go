// Package recording records terminal sessions as asciicast v2 files
// (.cast), the format asciinema plays back: what the server printed,
// with timing, never what was typed, so passwords typed at prompts
// aren't kept.
package recording

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"sync"
	"time"
	"unicode/utf8"
)

// Recorder writes one session's output.
type Recorder struct {
	mu       sync.Mutex
	f        *os.File
	start    time.Time
	pending  []byte // trailing bytes of an incomplete UTF-8 character
	writeErr error
	Path     string
}

var unsafe = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// New starts a recording in dir for a session on server, cols × rows.
func New(dir, server string, cols, rows int) (*Recorder, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	now := time.Now()
	pattern := fmt.Sprintf("%s-%s-*.cast", unsafe.ReplaceAllString(server, "_"), now.Format("2006-01-02-150405"))
	f, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return nil, err
	}
	header := map[string]any{"version": 2, "width": cols, "height": rows, "timestamp": now.Unix(), "title": server}
	if err := json.NewEncoder(f).Encode(header); err != nil {
		return nil, fmt.Errorf("write recording header: %w", errors.Join(err, f.Close(), os.Remove(f.Name())))
	}
	return &Recorder{f: f, start: now, Path: f.Name()}, nil
}

// output records what the server printed.
func (r *Recorder) output(p []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.f == nil || r.writeErr != nil {
		return
	}
	// A shell read may split a character. Encoding the halves separately
	// would turn both into replacement characters in the recording.
	if len(r.pending) != 0 {
		p = append(r.pending, p...)
		r.pending = nil
	}
	for i := len(p) - 1; i >= 0 && i >= len(p)-utf8.UTFMax; i-- {
		if utf8.RuneStart(p[i]) {
			if !utf8.FullRune(p[i:]) {
				r.pending = slices.Clone(p[i:])
				p = p[:i]
			}
			break
		}
	}
	r.write(p)
}

// write remembers the first failure without interrupting the live shell.
func (r *Recorder) write(p []byte) {
	if len(p) == 0 || r.writeErr != nil {
		return
	}
	event := []any{time.Since(r.start).Seconds(), "o", string(p)}
	if err := json.NewEncoder(r.f).Encode(event); err != nil {
		r.writeErr = fmt.Errorf("write recording: %w", err)
	}
}

// Close ends the recording and reports any errors writing the session.
func (r *Recorder) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.f == nil {
		return nil
	}
	r.write(r.pending)
	err := errors.Join(r.writeErr, r.f.Close())
	r.f = nil
	return err
}
