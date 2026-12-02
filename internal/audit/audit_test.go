package audit

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestLog(t *testing.T) {
	dir := t.TempDir()
	l := Open(dir)
	_ = l.Record(Entry{Server: "web", Action: "Restart service", Detail: "nginx.service"})
	_ = l.Record(Entry{Server: "db", Action: "Shut down", Error: errors.New("sudo: wrong password").Error()})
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
