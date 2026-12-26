package ops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/xmhrnx/serverus/internal/transport"
)

// ErrNeedsAdmin is returned when Windows refuses an action for lack of
// administrator rights. Unlike sudo, it has no way to ask for them on a
// connection that's already open.
var ErrNeedsAdmin = errors.New("this needs administrator rights: sign in as an administrator, or run Serverus as one when it's this computer")

// runWindows runs a PowerShell script on a Windows machine, with input
// on its stdin unless it's nil, and returns its output.
func runWindows(ctx context.Context, ex transport.Executor, script string, input []byte) (string, error) {
	command := transport.PowerShell(script)
	var out transport.Output
	var err error
	if input == nil {
		out, err = ex.Run(ctx, command)
	} else {
		in, ok := ex.(transport.InputRunner)
		if !ok {
			return "", transport.ErrUnsupported
		}
		out, err = in.RunInput(ctx, command, input)
	}
	if err != nil {
		return "", err
	}
	text := strings.TrimSpace(strings.TrimPrefix(string(out.Stdout), "\ufeff"))
	err = resultError("PowerShell", out)
	var ce *CommandError
	if errors.As(err, &ce) && ce.needsAdmin() {
		return text, ErrNeedsAdmin
	}
	return text, err
}

// needsAdmin reports whether Windows refused the command for lack of
// rights.
func (e *CommandError) needsAdmin() bool {
	m := strings.ToLower(e.Message)
	return strings.Contains(m, "access is denied") || strings.Contains(m, "access denied") || strings.Contains(m, "requires elevation") ||
		strings.Contains(m, "administrator privileges") || strings.Contains(m, "0x80070005") || strings.Contains(m, "permissiondenied")
}

// windowsJSON runs a script that prints one JSON value and returns it.
// A script that prints nothing yields the zero value.
func windowsJSON[T any](ctx context.Context, ex transport.Executor, script string) (T, error) {
	var v T
	out, err := runWindows(ctx, ex, script, nil)
	if err != nil || out == "" {
		return v, err
	}
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		return v, fmt.Errorf("reading Windows' answer: %w", err)
	}
	return v, nil
}

// readPassword is PowerShell for reading a line of UTF-8 from stdin into
// $w, as a SecureString; $null for an empty line.
const readPassword = `$w=(New-Object IO.StreamReader([Console]::OpenStandardInput(),[Text.Encoding]::UTF8)).ReadLine()
if($w){$w=ConvertTo-SecureString $w -AsPlainText -Force}else{$w=$null}
`
