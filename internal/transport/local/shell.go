package local

import (
	"context"
	"os"
	"sync"

	"github.com/aymanbagabas/go-pty"

	"github.com/xmhrnx/serverus/internal/transport"
)

// shell is a login shell attached to a pseudo-terminal (ConPTY on
// Windows).
type shell struct {
	pty  pty.Pty
	cmd  *pty.Cmd
	done chan struct{} // closed once the process is gone and the terminal closed

	mu     sync.Mutex
	closed bool // the terminal is closing; its handle must not be used
}

// newShell takes over p and the started cmd. Only the goroutine it
// starts closes p: ConPTY frees its handle on every close, so a second
// one corrupts the app's memory.
func newShell(p pty.Pty, cmd *pty.Cmd) *shell {
	s := &shell{pty: p, cmd: cmd, done: make(chan struct{})}
	go func() {
		defer close(s.done)
		_ = cmd.Wait() // the exit status of a shell isn't an error
		s.mu.Lock()
		s.closed = true
		s.mu.Unlock()
		_ = p.Close() // ends the reader
	}()
	return s
}

// OpenShell starts the user's shell.
func (c *Conn) OpenShell(ctx context.Context, cols, rows int) (transport.Shell, error) {
	p, err := pty.New()
	if err != nil {
		return nil, err
	}
	if err := p.Resize(cols, rows); err != nil {
		p.Close()
		return nil, err
	}
	name, args := userShell()
	cmd := p.Command(name, args...)
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "COLORTERM=truecolor")
	if home, err := os.UserHomeDir(); err == nil {
		cmd.Dir = home
	}
	if err := cmd.Start(); err != nil {
		p.Close()
		return nil, err
	}
	return newShell(p, cmd), nil
}

func (s *shell) Read(p []byte) (int, error) { return s.pty.Read(p) }

func (s *shell) Write(p []byte) (int, error) { return s.pty.Write(p) }

func (s *shell) Resize(cols, rows int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return os.ErrClosed
	}
	return s.pty.Resize(cols, rows)
}
