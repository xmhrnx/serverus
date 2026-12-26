package session

import (
	"errors"

	"github.com/xmhrnx/serverus/internal/transport"
)

// watch waits for the connection to end and records why.
func (s *Session) watch(gen int, conn transport.Conn) {
	err := conn.Wait()
	s.mu.Lock()
	// Disconnect advances the generation before closing the connection.
	// Any other return from Wait is an unexpected disconnect.
	if gen != s.generation {
		s.mu.Unlock()
		return
	}
	if err == nil {
		err = errors.New("the server closed the connection")
	}
	s.cancel()
	s.conn, s.collector = nil, nil
	s.sudoPassword = ""
	s.latency = 0
	s.state, s.err = Failed, err
	s.mu.Unlock()
	// Release auxiliary resources, including a jump host, on remote EOF.
	_ = conn.Close()
	s.notify()
	if s.hooks.OnDisconnect != nil {
		s.hooks.OnDisconnect(s, err)
	}
}
