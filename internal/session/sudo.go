package session

import (
	"context"

	"github.com/xmhrnx/serverus/internal/transport"
)

// sudoExecutor runs commands on the connection and asks for the sudo
// password through the session's hook, remembering it until the
// connection ends.
type sudoExecutor struct {
	run transport.Executor
	in  transport.InputRunner
	s   *Session
	gen int
}

func (e sudoExecutor) Run(ctx context.Context, command string) (transport.Output, error) {
	return e.run.Run(ctx, command)
}

func (e sudoExecutor) RunInput(ctx context.Context, command string, input []byte) (transport.Output, error) {
	return e.in.RunInput(ctx, command, input)
}

// SudoPassword returns the remembered password, or asks for one.
func (e sudoExecutor) SudoPassword(retry bool) (string, bool) {
	s := e.s
	s.sudoMu.Lock()
	defer s.sudoMu.Unlock()
	s.mu.RLock()
	pw, active := s.sudoPassword, s.generation == e.gen && s.conn != nil
	s.mu.RUnlock()
	if !active {
		return "", false
	}
	if !retry && pw != "" {
		return pw, true
	}

	// Never block Disconnect on the UI's answer, or cache an answer
	// that arrived after disconnecting or switching connections.
	pw, ok := s.hooks.SudoPassword(s, retry)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.generation != e.gen || s.conn == nil {
		return "", false
	}
	if !ok {
		pw = ""
	}
	s.sudoPassword = pw
	return pw, ok
}
