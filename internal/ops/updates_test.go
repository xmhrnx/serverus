package ops

import "testing"

func TestParseUpdates(t *testing.T) {
	apt := "Listing...\nopenssl/noble-security 3.0.13-0ubuntu3.4 amd64 [upgradable from: 3.0.13-0ubuntu3.1]\ncurl/noble-updates 8.5.0-2ubuntu10.5 amd64 [upgradable from: 8.5.0-2ubuntu10.4]\n"
	u := parseUpdates("apt-get", apt)
	if len(u) != 2 || u[0].Name != "openssl" || !u[0].Security || u[1].Security || u[1].From != "8.5.0-2ubuntu10.4" || u[1].To != "8.5.0-2ubuntu10.5" {
		t.Fatalf("apt %+v", u)
	}
	dnf := "\nopenssl-libs.x86_64   1:3.2.2-3.fc41   updates\nvim-minimal.x86_64    2:9.1.785-1.fc41   updates\n@@security\nFEDORA-2026-1 Important/Sec. openssl-libs-1:3.2.2-3.fc41.x86_64\n"
	u = parseUpdates("dnf", dnf)
	if len(u) != 2 || !u[0].Security || u[1].Security || u[0].Name != "openssl-libs" {
		t.Fatalf("dnf %+v", u)
	}
	pac := "linux 6.12.1.arch1-1 -> 6.12.4.arch1-1\n"
	if u = parseUpdates("pacman", pac); len(u) != 1 || u[0].To != "6.12.4.arch1-1" {
		t.Fatalf("pacman %+v", u)
	}
	zyp := "S | Repository | Name | Current Version | Available Version | Arch\n--+---\nv | Main Update | libopenssl3 | 3.1.4-1 | 3.1.4-2 | x86_64\n@@security\nRepository | Name | Category | Severity | Interactive | Status | Summary\nMain | openSUSE-2026-1 | security | important | --- | needed | openssl\n"
	if u = parseUpdates("zypper", zyp); len(u) != 1 || u[0].Name != "libopenssl3" || u[0].To != "3.1.4-2" {
		t.Fatalf("zypper %+v", u)
	}
	apk := "musl-1.2.4-r2 < 1.2.4-r3\n"
	if u = parseUpdates("apk", apk); len(u) != 1 || u[0].Name != "musl" || u[0].From != "1.2.4-r2" {
		t.Fatalf("apk %+v", u)
	}
}
