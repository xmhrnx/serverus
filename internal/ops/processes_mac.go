package ops

import (
	"context"
	"path"
	"strconv"
	"strings"
	"time"
)

// listMac lists a Mac's processes. BSD ps prints the program and the
// command line, which both can have spaces, only one per call.
func (p RemoteProcesses) listMac(ctx context.Context) ([]Process, error) {
	const script = `echo "self $$"; ps -Axww -r -o pid=,ppid=,user=,pcpu=,pmem=,rss=,etime=,stat=,tty=,comm=; echo @@args; ps -Axww -o pid=,args=`
	out, err := run(ctx, p.Exec, "LC_ALL=C sh -c "+Quote(script))
	if err != nil {
		return nil, err
	}
	self, rest, _ := strings.Cut(out, "\n")
	selfPID, _ := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(self, "self")), 10, 32)
	procs := withoutOwnCommands(parseMacPS(rest), int32(selfPID))
	return procs[:min(len(procs), processLimit)], nil
}

func parseMacPS(out string) []Process {
	list, sections := cutSections(out)
	command := map[string]string{}
	for line := range strings.SplitSeq(sections["args"], "\n") {
		if pid, args, ok := strings.Cut(strings.TrimSpace(line), " "); ok {
			command[pid] = strings.TrimSpace(args)
		}
	}
	var procs []Process
	for line := range strings.SplitSeq(list, "\n") {
		f := strings.Fields(line)
		if len(f) < 10 {
			continue
		}
		pid, err := strconv.ParseInt(f[0], 10, 32)
		if err != nil {
			continue
		}
		ppid, _ := strconv.ParseInt(f[1], 10, 32)
		cpu, _ := strconv.ParseFloat(f[3], 64)
		mem, _ := strconv.ParseFloat(f[4], 64)
		rss, _ := strconv.ParseUint(f[5], 10, 64)
		program := strings.Join(f[9:], " ")
		p := Process{
			PID: int32(pid), PPID: int32(ppid), User: f[2], CPU: cpu, Memory: mem, RSS: rss * 1024,
			Elapsed: parseElapsed(f[6]), State: f[7], Name: path.Base(program), Command: command[f[0]],
		}
		if !strings.HasPrefix(f[8], "?") {
			p.TTY = f[8]
		}
		if p.Command == "" {
			p.Command = program
		}
		procs = append(procs, p)
	}
	return procs
}

// parseElapsed reads ps's [[days-]hours:]minutes:seconds.
func parseElapsed(s string) time.Duration {
	days, clock, ok := strings.Cut(s, "-")
	if !ok {
		days, clock = "0", s
	}
	d, _ := strconv.Atoi(days)
	total := 0
	for part := range strings.SplitSeq(clock, ":") {
		n, _ := strconv.Atoi(part)
		total = total*60 + n
	}
	return time.Duration(d)*24*time.Hour + time.Duration(total)*time.Second
}
