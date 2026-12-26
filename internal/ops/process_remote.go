package ops

import (
	"github.com/xmhrnx/serverus/internal/transport"
)

// RemoteProcesses manages a server's processes with ps and kill, or
// PowerShell on Windows. OS is the server's, as runtime.GOOS names it;
// "" is Linux.
type RemoteProcesses struct {
	Exec transport.Executor
	OS   string
}

// processLimit bounds the list to the busiest processes.
const processLimit = 400
