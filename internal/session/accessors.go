package session

import (
	"errors"

	"github.com/xmhrnx/serverus/internal/transport"
)

func (s *Session) connection() (transport.Conn, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.conn == nil {
		return nil, 0, errors.New("not connected")
	}
	return s.conn, s.generation, nil
}

// Terminal returns the connection's shell opener.
func (s *Session) Terminal() (transport.Terminal, error) {
	c, _, err := s.connection()
	if err != nil {
		return nil, err
	}
	if t, ok := c.(transport.Terminal); ok {
		return t, nil
	}
	return nil, transport.ErrUnsupported
}

// Executor returns the connection's command runner.
func (s *Session) Executor() (transport.Executor, error) {
	c, gen, err := s.connection()
	if err != nil {
		return nil, err
	}
	e, ok := c.(transport.Executor)
	if !ok {
		return nil, transport.ErrUnsupported
	}
	if in, ok := c.(transport.InputRunner); ok && s.hooks.SudoPassword != nil {
		return sudoExecutor{run: e, in: in, s: s, gen: gen}, nil
	}
	return e, nil
}
