package audit

import (
	"bytes"
	"strings"
	"testing"
)

func TestLog(t *testing.T) {
	dir := t.TempDir()
	l := Open(dir)
	if err := l.Record(Entry{Server: "web", Action: "Restart service", Detail: "nginx.service"}); err != nil {
		t.Fatal(err)
	}
	if err := l.Record(Entry{Server: "db", Action: "Shut down", Error: "sudo: wrong password"}); err != nil {
		t.Fatal(err)
	}
	e := Open(dir).Entries() // a new log reads the file
	if len(e) != 2 || e[0].Action != "Shut down" || e[0].OK() || !e[1].OK() || e[1].Time.IsZero() {
		t.Fatalf("%+v", e)
	}
	var b bytes.Buffer
	if err := WriteCSV(&b, e); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "db,Shut down,,failed,sudo: wrong password") {
		t.Fatalf("csv %q", b.String())
	}
}

func TestFailedRecordDoesNotChangeCache(t *testing.T) {
	dir := t.TempDir()
	l := Open(dir)
	if got := l.Entries(); len(got) != 0 {
		t.Fatalf("unexpected initial entries: %v", got)
	}
	l.path = dir // opening a directory for write must fail
	if err := l.Record(Entry{Action: "save"}); err == nil {
		t.Fatal("expected write failure")
	}
	if got := l.Entries(); len(got) != 0 {
		t.Fatalf("failed append changed history: %v", got)
	}
}

func TestReloadKeepsEntriesAfterLongLine(t *testing.T) {
	dir := t.TempDir()
	l := Open(dir)
	for _, entry := range []Entry{{Action: "first", Error: strings.Repeat("a", 1<<20)}, {Action: "second"}} {
		if err := l.Record(entry); err != nil {
			t.Fatal(err)
		}
	}
	if got := Open(dir).Entries(); len(got) != 2 || got[0].Action != "second" || got[1].Action != "first" {
		t.Fatalf("unexpected history after reload (%d entries)", len(got))
	}
}
