package sshconfig

import (
	"strings"
	"testing"

	"github.com/xmhrnx/serverus/internal/domain"
)

const config = `
# my servers
Host *
    ServerAliveInterval 30

Host bastion
    HostName bastion.example.com
    User ops
    IdentityFile ~/.ssh/id_ed25519

Host web db
    HostName 10.0.0.5
    User deploy
    Port 2222
    ProxyJump bastion

Match host foo
    User nobody
`

func TestParseAndImport(t *testing.T) {
	hosts := Parse(strings.NewReader(config))
	if len(hosts) != 3 || hosts[0].Alias != "bastion" || hosts[0].IdentityFile != "~/.ssh/id_ed25519" || hosts[1].Port != 2222 || hosts[2].ProxyJump != "bastion" {
		t.Fatalf("%+v", hosts)
	}
	existing := []domain.Server{{Protocol: domain.ProtocolSSH, Host: "10.0.0.5", Port: 2222, Username: "deploy"}}
	servers := Servers(hosts, existing, "Imported")
	if len(servers) != 1 || servers[0].Name != "bastion" || servers[0].Auth != domain.AuthKey {
		t.Fatalf("existing hosts are skipped: %+v", servers)
	}
	servers = Servers(hosts, nil, "Imported")
	if len(servers) != 3 || servers[1].JumpHostID != servers[0].ID || servers[1].Auth != domain.AuthAgent {
		t.Fatalf("%+v", servers)
	}
}
