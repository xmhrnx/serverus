package local

import (
	"errors"
	"os"
)

// Close ends the shell's process; the terminal closes once it's gone.
func (s *shell) Close() error {
	if err := s.cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return err
	}
	return nil
}
