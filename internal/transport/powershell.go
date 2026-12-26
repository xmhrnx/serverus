package transport

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"strings"
	"unicode/utf16"
)

// powerShellHead makes a script's output UTF-8 whatever the console's
// code page, and its errors plain text on standard error.
const powerShellHead = `$ProgressPreference='SilentlyContinue';$ErrorActionPreference='Stop'
try{[Console]::OutputEncoding=New-Object Text.UTF8Encoding $false}catch{}
try{
`

const powerShellTail = `
}catch{[Console]::Error.WriteLine($_.Exception.Message);exit 1}`

// PowerShell returns the command line that runs script with Windows
// PowerShell. The script is encoded, so the command means the same to
// cmd.exe and to PowerShell, either of which can be the shell of a
// Windows SSH server.
func PowerShell(script string) string {
	units := utf16.Encode([]rune(powerShellHead + script + powerShellTail))
	b := make([]byte, 0, len(units)*2)
	for _, u := range units {
		b = binary.LittleEndian.AppendUint16(b, u)
	}
	return powerShellCommand + base64.StdEncoding.EncodeToString(b)
}

const powerShellCommand = "powershell.exe -NoProfile -NonInteractive -ExecutionPolicy Bypass -OutputFormat Text -EncodedCommand "

// PowerShellArgs splits a command line PowerShell made into the program
// and its arguments, to start it without a shell in between; ok is
// false for any other command.
func PowerShellArgs(command string) (args []string, ok bool) {
	if !strings.HasPrefix(command, powerShellCommand) {
		return nil, false
	}
	return strings.Fields(command), true
}

// PowerShellQuote returns s as a single-quoted PowerShell string.
// PowerShell also ends such a string at the typographic quotes.
func PowerShellQuote(s string) string {
	return "'" + strings.NewReplacer("'", "''", "‘", "‘‘", "’", "’’", "‚", "‚‚", "‛", "‛‛").Replace(s) + "'"
}

// DetectOS asks the server behind ex which operating system it runs, in
// runtime.GOOS's terms: "darwin", "windows", or "linux" for every other
// Unix and for servers that don't say.
func DetectOS(ctx context.Context, ex Executor) string {
	out, err := ex.Run(ctx, "uname -s")
	if err != nil {
		return "linux"
	}
	name := strings.ToLower(strings.TrimSpace(string(out.Stdout)))
	switch {
	case strings.HasPrefix(name, "darwin"):
		return "darwin"
	case strings.HasPrefix(name, "mingw"), strings.HasPrefix(name, "msys"), strings.HasPrefix(name, "cygwin"), strings.HasPrefix(name, "windows"):
		return "windows" // a Unix toolset on the PATH
	case out.ExitCode == 0 && name != "":
		return "linux"
	}
	out, err = ex.Run(ctx, "cmd.exe /c ver")
	if err == nil && strings.Contains(string(out.Stdout), "Windows") {
		return "windows"
	}
	return "linux"
}
