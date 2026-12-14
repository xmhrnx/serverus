//go:build windows

package sshx

import (
	"context"
	"net"
	"os"
	"time"

	"github.com/Microsoft/go-winio"
)

// dialAgent opens Windows' OpenSSH agent or the configured named pipe.
func dialAgent(ctx context.Context) (net.Conn, error) {
	pipe := os.Getenv("SSH_AUTH_SOCK")
	if pipe == "" {
		pipe = `\\.\pipe\openssh-ssh-agent`
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return winio.DialPipeContext(ctx, pipe)
}
