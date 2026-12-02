package ops

import "testing"

func TestParseJournal(t *testing.T) {
	out := `{"__REALTIME_TIMESTAMP":"1764700000000000","PRIORITY":"3","SYSLOG_IDENTIFIER":"sshd","_SYSTEMD_UNIT":"ssh.service","MESSAGE":"error: kex_exchange_identification"}
{"__REALTIME_TIMESTAMP":"1764700001000000","PRIORITY":"6","_COMM":"cron","MESSAGE":[104,105,255]}
not json
`
	e := parseJournal(out)
	if len(e) != 2 || e[0].Priority != 3 || e[0].Source != "sshd" || e[0].Unit != "ssh.service" || e[0].Time.Unix() != 1764700000 {
		t.Fatalf("%+v", e)
	}
	if e[1].Source != "cron" || e[1].Message != "hi?" {
		t.Fatalf("%+v", e[1])
	}
	if PriorityName(3) != "error" {
		t.Fatal("names")
	}
}
