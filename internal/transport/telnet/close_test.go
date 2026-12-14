package telnet

import (
	"errors"
	"io"
	"net"
	"testing"
)

func TestWaitPreservesFirstClose(t *testing.T) {
	for _, remote := range []bool{true, false} {
		client, server := net.Pipe()
		c := &Conn{nc: client, done: make(chan struct{})}
		s := &shell{c: c}
		var want error
		if remote {
			want = io.EOF
		} else {
			c.Close()
		}
		server.Close()
		if _, err := s.Read(make([]byte, 1)); err == nil {
			t.Fatal("read from closed connection succeeded")
		}
		if err := c.Wait(); !errors.Is(err, want) {
			t.Errorf("remote close = %v, Wait() = %v, want %v", remote, err, want)
		}
	}
}
