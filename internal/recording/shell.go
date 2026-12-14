package recording

import (
	"errors"

	"github.com/xmhrnx/serverus/internal/transport"
)

// shell is a transport.Shell whose output is also recorded.
type shell struct {
	transport.Shell
	rec *Recorder
}

// Wrap returns sh recording its output into rec; closing it closes rec.
func Wrap(sh transport.Shell, rec *Recorder) transport.Shell { return &shell{Shell: sh, rec: rec} }

func (s *shell) Read(p []byte) (int, error) {
	n, err := s.Shell.Read(p)
	if n > 0 {
		s.rec.output(p[:n])
	}
	return n, err
}

func (s *shell) Close() error {
	return errors.Join(s.Shell.Close(), s.rec.Close())
}
