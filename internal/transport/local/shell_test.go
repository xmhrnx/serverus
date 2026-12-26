package local

import (
	"io"
	"sync"
	"testing"
	"time"

	"github.com/aymanbagabas/go-pty"
)

// countingPty counts how often the pseudo-terminal under a shell is
// closed.
type countingPty struct {
	pty.Pty
	mu     sync.Mutex
	closes int
}

func (p *countingPty) Close() error {
	p.mu.Lock()
	p.closes++
	p.mu.Unlock()
	return p.Pty.Close()
}

func (p *countingPty) closed() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.closes
}

// Windows frees the pseudo console on every Close, so closing it twice
// corrupts the heap and ends the app.
func TestShellClosesPtyOnce(t *testing.T) {
	for name, end := range map[string]func(*shell){
		"closed by the app": func(s *shell) { s.Close() },
		"closed twice":      func(s *shell) { s.Close(); s.Close() },
	} {
		t.Run(name, func(t *testing.T) {
			real, err := pty.New()
			if err != nil {
				t.Skipf("no pseudo-terminal: %v", err)
			}
			p := &countingPty{Pty: real}
			cmdName, args := userShell()
			cmd := real.Command(cmdName, args...)
			if err := cmd.Start(); err != nil {
				real.Close()
				t.Skipf("no shell: %v", err)
			}
			s := newShell(p, cmd)
			drained := make(chan struct{})
			go func() { _, _ = io.Copy(io.Discard, s); close(drained) }()
			end(s)
			select {
			case <-s.done:
			case <-time.After(10 * time.Second):
				t.Fatal("the shell's process wasn't reaped")
			}
			<-drained
			if n := p.closed(); n != 1 {
				t.Errorf("pseudo-terminal closed %d times, want 1", n)
			}
			if err := s.Resize(80, 24); err == nil {
				t.Error("resizing a closed shell succeeded")
			}
		})
	}
}
