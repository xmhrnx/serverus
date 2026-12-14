// Package audit keeps the activity log: every change Serverus makes to
// a server (power, services, processes, files, drives, users, firewall,
// updates, schedules) and to its own setup, with when, where and whether
// it worked, in an append-only file in the data folder.
package audit

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Entry is one thing done.
type Entry struct {
	Time   time.Time `json:"time"`
	Server string    `json:"server,omitempty"` // the server's name, "" for the app
	Action string    `json:"action"`           // "Restart service", "Delete file"
	Detail string    `json:"detail,omitempty"` // what it was done to
	Error  string    `json:"error,omitempty"`  // why it failed, "" when it worked
}

// OK reports whether it worked.
func (e Entry) OK() bool { return e.Error == "" }

// Log is the activity log file.
type Log struct {
	path string

	mu      sync.Mutex
	entries []Entry // the newest, oldest first
	loaded  bool
}

// keep is how many entries are held in memory and shown.
const keep = 5000

// Open returns the log kept in dir.
func Open(dir string) *Log { return &Log{path: filepath.Join(dir, "activity.jsonl")} }

// Record appends e, stamping its time.
func (l *Log) Record(e Entry) error {
	if e.Time.IsZero() {
		e.Time = time.Now()
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if err := errors.Join(json.NewEncoder(f).Encode(e), f.Close()); err != nil {
		return fmt.Errorf("append activity: %w", err)
	}
	if l.loaded {
		l.remember(e)
	}
	return nil
}

func (l *Log) remember(e Entry) {
	l.entries = append(l.entries, e)
	if len(l.entries) > keep {
		l.entries[0] = Entry{}
		l.entries = l.entries[1:]
	}
}

// Entries returns the newest entries, newest first.
func (l *Log) Entries() []Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.load()
	out := make([]Entry, len(l.entries))
	for i, e := range l.entries {
		out[len(out)-1-i] = e
	}
	return out
}

// load reads the file the first time it's needed.
func (l *Log) load() {
	if l.loaded {
		return
	}
	l.loaded = true
	f, err := os.Open(l.path)
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	if err != nil {
		slog.Warn("open activity log", "error", err)
		return
	}
	defer f.Close()
	// Read whole lines even when a single operation produced a long error.
	// Ignore a damaged line without losing the rest of the history.
	reader := bufio.NewReader(f)
	for {
		line, err := reader.ReadBytes('\n')
		var e Entry
		if len(line) > 0 && json.Unmarshal(line, &e) == nil {
			l.remember(e)
		}
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			slog.Warn("read activity log", "error", err)
			return
		}
	}
}
