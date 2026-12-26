package session

import (
	"context"
	"runtime"
	"time"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/transport"
)

// osTimeout bounds asking a server for its operating system; embedded
// devices may accept a command and never answer.
const osTimeout = 8 * time.Second

func detectOS(ctx context.Context, srv domain.Server, conn transport.Conn) string {
	if srv.Protocol == domain.ProtocolLocal {
		return runtime.GOOS
	}
	ex, ok := conn.(transport.Executor)
	if !ok {
		return "linux"
	}
	ctx, cancel := context.WithTimeout(ctx, osTimeout)
	defer cancel()
	return transport.DetectOS(ctx, ex)
}

// OS is the server's operating system: "linux" (any Unix but macOS),
// "darwin" or "windows". It's a guess of "linux" until the first
// connection to a remote server.
func (s *Session) OS() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	switch {
	case s.server.Protocol == domain.ProtocolLocal:
		return runtime.GOOS
	case s.os == "":
		return "linux"
	}
	return s.os
}
