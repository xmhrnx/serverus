package ops

import "testing"

func TestParseFirewalls(t *testing.T) {
	ufw := "Status: active\nLogging: on (low)\nDefault: deny (incoming), allow (outgoing), disabled (routed)\nNew profiles: skip\n\n     To                         Action      From\n     --                         ------      ----\n[ 1] 22/tcp                     ALLOW IN    Anywhere\n[ 2] 443                        DENY IN     10.0.0.0/8\n[ 3] 22/tcp (v6)                ALLOW IN    Anywhere (v6)\n"
	st := parseUFW(ufw)
	if !st.Active || len(st.Rules) != 3 || st.Rules[1].Action != "DENY" || st.Rules[1].From != "10.0.0.0/8" || !st.Rules[2].V6 || st.Rules[2].To != "22/tcp" {
		t.Fatalf("ufw %+v", st)
	}
	if parseUFW("Status: inactive\n").Active {
		t.Fatal("inactive")
	}
	fd := "running\n@@\npublic (active)\n  target: default\n  services: dhcpv6-client ssh\n  ports: 8080/tcp 9000-9100/udp\n"
	st = parseFirewalld(fd)
	if !st.Active || len(st.Rules) != 4 || st.Rules[2].ID != "port:8080/tcp" {
		t.Fatalf("firewalld %+v", st)
	}
}

func TestParseCrontab(t *testing.T) {
	jobs := ParseCrontab("# m h dom mon dow command\nMAILTO=me\n*/5 * * * * /usr/local/bin/backup.sh --quiet\n@reboot /opt/app/start\n# 0 3 * * 1 apt-get update\n")
	if len(jobs) != 3 || jobs[0].Schedule != "*/5 * * * *" || jobs[0].Command != "/usr/local/bin/backup.sh --quiet" || jobs[1].Schedule != "@reboot" || !jobs[2].Comment {
		t.Fatalf("%+v", jobs)
	}
}

func TestParseTimers(t *testing.T) {
	out := `[{"next":1764720000000000,"left":1,"last":0,"passed":null,"unit":"apt-daily.timer","activates":"apt-daily.service"}]`
	tm := parseTimers(out)
	if len(tm) != 1 || tm[0].Unit != "apt-daily.timer" || tm[0].Next == "" || tm[0].Last != "" {
		t.Fatalf("%+v", tm)
	}
}
