package session

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/transport"
	"github.com/xmhrnx/serverus/internal/transport/local"
)

type droppedConn struct {
	transport.Conn
	err error
}

func (c droppedConn) Wait() error { return c.err }

func TestUnexpectedDisconnect(t *testing.T) {
	for _, cause := range []error{nil, errors.New("network failure")} {
		synctest.Test(t, func(t *testing.T) {
			conn := local.Open()
			var reported error
			dial := transport.DialerFunc(func(context.Context, domain.Server) (transport.Conn, error) {
				return droppedConn{conn, cause}, nil
			})
			m := NewManager(dial, func() {}, nil, Hooks{
				OnDisconnect: func(_ *Session, err error) { reported = err },
			})
			s := m.Get(domain.Server{})
			s.Connect()
			synctest.Wait()
			state, err := s.State()
			if state != Failed || err == nil || reported != err || (cause != nil && !errors.Is(err, cause)) {
				t.Fatalf("state = %v, err = %v, disconnect hook = %v, cause = %v", state, err, reported, cause)
			}
			if err := conn.Wait(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestDisconnectWhilePrompting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reply := make(chan struct{})
		s := &Session{state: Connected, conn: local.Open(), notify: func() {}, hooks: Hooks{
			SudoPassword: func(*Session, bool) (string, bool) {
				<-reply
				return "old answer", true
			},
		}}
		ex, err := s.Executor()
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			if pw, ok := ex.(sudoExecutor).SudoPassword(false); ok || pw != "" {
				t.Error("accepted an answer after disconnect")
			}
		}()
		synctest.Wait()
		s.Disconnect()
		close(reply)
		synctest.Wait()
		if s.sudoPassword != "" {
			t.Error("cached an answer after disconnect")
		}
	})
}

func TestExplicitDisconnect(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dial := transport.DialerFunc(func(context.Context, domain.Server) (transport.Conn, error) {
			return struct{ transport.Conn }{local.Open()}, nil
		})
		var calls int
		m := NewManager(dial, func() {}, nil, Hooks{
			OnDisconnect: func(_ *Session, err error) {
				calls++
				if err != nil {
					t.Errorf("explicit disconnect reported %v", err)
				}
			},
		})
		s := m.Get(domain.Server{})
		s.Connect()
		synctest.Wait()
		s.Disconnect()
		synctest.Wait()
		if state, err := s.State(); state != Disconnected || err != nil || calls != 1 {
			t.Errorf("state = %v, err = %v, disconnect calls = %d", state, err, calls)
		}
	})
}
