//go:build !windows

package sshx

import (
	"context"
	"errors"
	"net"
	"os"
)

func dialAgent(ctx context.Context) (net.Conn, error) {
	sock := os.Getenv("SSH_AUTH_SOCK")
	if sock == "" {
		return nil, errors.New("no SSH agent is running (SSH_AUTH_SOCK is not set)")
	}
	return (&net.Dialer{}).DialContext(ctx, "unix", sock)
}
