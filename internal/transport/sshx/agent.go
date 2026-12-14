package sshx

import (
	"context"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// Agent signers use the socket for signing, even after Signers returns.
// A canceled or completed handshake releases it, including on errors.
func agentSigners(ctx context.Context) ([]ssh.Signer, error) {
	conn, err := dialAgent(ctx)
	if err != nil {
		return nil, err
	}
	context.AfterFunc(ctx, func() { conn.Close() })
	return agent.NewClient(conn).Signers()
}
