package ops

import "testing"

func TestParseAccounts(t *testing.T) {
	out := "root:x:0:0:root:/root:/bin/bash\ndaemon:x:1:1:daemon:/usr/sbin:/usr/sbin/nologin\nradxa:x:1000:1000:,,,:/home/radxa:/bin/bash\nbob:x:1001:1001::/home/bob:/bin/sh\n" +
		"@@group\nroot:x:0:\nsudo:x:27:radxa\nusers:x:100:radxa,bob\n" +
		"@@locked\nbob\n" +
		"@@who\nradxa    pts/0        2026-12-02 17:40 (192.168.11.5)\n" +
		"@@last\nradxa    pts/0        192.168.11.5     Wed Dec  2 17:40   still logged in\n\nwtmp begins Mon Nov  3 10:00:00 2026\n"
	info := parseAccounts(out)
	if len(info.Accounts) != 4 || info.AdminGroup != "sudo" {
		t.Fatalf("%+v", info)
	}
	r := info.Accounts[2]
	if r.Name != "radxa" || !r.Admin || !r.Person() || r.Locked || len(r.Groups) != 2 {
		t.Fatalf("radxa %+v", r)
	}
	if !info.Accounts[3].Locked || info.Accounts[1].Person() {
		t.Fatalf("bob/daemon %+v %+v", info.Accounts[3], info.Accounts[1])
	}
	if len(info.Online) != 1 || info.Online[0].From != "192.168.11.5" || info.Online[0].Terminal != "pts/0" {
		t.Fatalf("who %+v", info.Online)
	}
	if len(info.Recent) != 1 {
		t.Fatalf("last %q", info.Recent)
	}
}
