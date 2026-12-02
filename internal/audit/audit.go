// Package audit keeps the activity log: every change Serverus makes to
// a server (power, services, processes, files, drives, users, firewall,
// updates, schedules) and to its own setup, with when, where and whether
// it worked, in an append-only file in the data folder.
package audit

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"io"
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
	l.load()
	l.entries = append(l.entries, e)
	if len(l.entries) > keep {
		l.entries = l.entries[len(l.entries)-keep:]
	}
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewEncoder(f).Encode(e)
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
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		var e Entry
		if json.Unmarshal(sc.Bytes(), &e) == nil {
			l.entries = append(l.entries, e)
		}
	}
	if len(l.entries) > keep {
		l.entries = l.entries[len(l.entries)-keep:]
	}
}

// WriteCSV writes entries as CSV, for a spreadsheet or an auditor.
func WriteCSV(w io.Writer, entries []Entry) error {
	c := csv.NewWriter(w)
	_ = c.Write([]string{"time", "server", "action", "detail", "result", "error"})
	for _, e := range entries {
		result := "ok"
		if !e.OK() {
			result = "failed"
		}
		if err := c.Write([]string{e.Time.Format(time.RFC3339), e.Server, e.Action, e.Detail, result, e.Error}); err != nil {
			return err
		}
	}
	c.Flush()
	return c.Error()
}
