package ops

import (
	"context"
	"fmt"
	"strings"

	"github.com/xmhrnx/serverus/internal/transport"
)

type psLine struct {
	ID, Names, Image, State, Status, Ports, CreatedAt string
}

type statsLine struct {
	ID, Name, CPUPerc, MemUsage string
}

// List returns every container with live CPU and memory use for the
// running ones.
func (d Docker) List(ctx context.Context) ([]Container, error) {
	const windows = `if(!(Get-Command docker -ErrorAction SilentlyContinue)){'NODOCKER';exit 0}
$ErrorActionPreference='Continue'
docker ps -a --no-trunc --format '{{json .}}'
if($LASTEXITCODE){exit $LASTEXITCODE}
'@@stats'
docker stats --no-stream --format '{{json .}}'
exit 0`
	const cmd = `command -v docker >/dev/null || { echo NODOCKER; exit 0; }
docker ps -a --no-trunc --format '{{json .}}'
echo @@stats
docker stats --no-stream --format '{{json .}}' 2>/dev/null`
	out, err := d.run(ctx, cmd, windows)
	if err != nil {
		if m := strings.ToLower(err.Error()); strings.Contains(m, "docker daemon") || strings.Contains(m, "docker api") {
			return nil, ErrDockerDown
		}
		return nil, err
	}
	if strings.HasPrefix(strings.TrimSpace(out), "NODOCKER") {
		return nil, ErrNoDocker
	}
	list, stats, _ := strings.Cut(out, "@@stats")
	return parseContainers(list, stats), nil
}

// Do performs action on the container.
func (d Docker) Do(ctx context.Context, id string, action ContainerAction) error {
	_, err := d.run(ctx, fmt.Sprintf("docker %s %s", action, Quote(id)),
		fmt.Sprintf("docker %s %s;exit $LASTEXITCODE", action, transport.PowerShellQuote(id)))
	return err
}

// Logs returns the container's latest log lines.
func (d Docker) Logs(ctx context.Context, id string, lines int) (string, error) {
	// cmd.exe merges the two outputs; PowerShell would turn the lines
	// of the second into error records.
	return d.run(ctx, fmt.Sprintf("docker logs --tail %d --timestamps %s 2>&1", lines, Quote(id)),
		fmt.Sprintf("cmd.exe /c %s;exit $LASTEXITCODE", transport.PowerShellQuote(fmt.Sprintf("docker logs --tail %d --timestamps %s 2>&1", lines, id))))
}

// run runs a docker command: command on Unix, windows on Windows.
func (d Docker) run(ctx context.Context, command, windows string) (string, error) {
	switch d.OS {
	case "windows":
		return runWindows(ctx, d.Exec, windows, nil)
	case "darwin":
		command = macPath + command
	}
	return runPrivileged(ctx, d.Exec, command)
}
