package ops

import (
	"errors"
	"os"
)

func signalOrKill(proc *os.Process, sig os.Signal) error {
	if err := proc.Signal(sig); err != nil {
		if errors.Is(err, errors.ErrUnsupported) { // Windows has no signals
			return proc.Kill()
		}
		return err
	}
	return nil
}
