package terminal

import (
	"errors"
	"io"
	"testing"
	"testing/synctest"
)

type failedShell struct {
	readErr, closeErr error
}

func (s failedShell) Read([]byte) (int, error)  { return 0, s.readErr }
func (failedShell) Write(p []byte) (int, error) { return len(p), nil }
func (failedShell) Resize(int, int) error       { return nil }
func (s failedShell) Close() error              { return s.closeErr }

func TestSessionShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		readErr := errors.New("lost connection")
		closeErr := errors.New("recording failed")
		session := Start(NewScreen(80, 24, 50, nil), failedShell{readErr, closeErr})
		synctest.Wait()
		if !session.Ended() || !errors.Is(session.Err(), readErr) || !errors.Is(session.Err(), closeErr) {
			t.Fatalf("session did not report both failures: %v", session.Err())
		}
		normal := Start(NewScreen(80, 24, 50, nil), failedShell{io.EOF, io.EOF})
		synctest.Wait()
		if !normal.Ended() || normal.Err() != nil {
			t.Fatalf("normal exit: %v", normal.Err())
		}
	})
}
