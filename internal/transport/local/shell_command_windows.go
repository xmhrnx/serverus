//go:build windows

package local

import (
	"context"
	"os/exec"
	"syscall"

	"github.com/xmhrnx/serverus/internal/transport"
)

// createNoWindow is CREATE_NO_WINDOW.
const createNoWindow = 0x08000000

// shellCommand runs command with Windows PowerShell, without flashing a
// console window: the app has no console for it to use.
func shellCommand(ctx context.Context, command string) *exec.Cmd {
	args, ok := transport.PowerShellArgs(command)
	if !ok {
		args = []string{"powershell.exe", "-NoProfile", "-NonInteractive", "-Command", command}
	}
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	return cmd
}
