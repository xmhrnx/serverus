package connector

import (
	"context"
	"testing"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/transport/sshx"
)

func TestCanceledDialReturnsNilConnection(t *testing.T) {
	c := New(sshx.Options{})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, protocol := range []domain.Protocol{domain.ProtocolSSH, domain.ProtocolTelnet, domain.ProtocolFTP} {
		conn, err := c.Dial(ctx, domain.Server{Protocol: protocol, Host: "127.0.0.1"})
		if err == nil || conn != nil {
			t.Errorf("%v dial returned %T, %v", protocol, conn, err)
		}
	}
}
