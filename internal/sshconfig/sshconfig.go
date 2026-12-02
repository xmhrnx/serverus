// Package sshconfig reads OpenSSH's ~/.ssh/config, to import its hosts
// as servers.
package sshconfig

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/xmhrnx/serverus/internal/domain"
)

// Host is a Host block of the config.
type Host struct {
	Alias, HostName, User, IdentityFile, ProxyJump string
	Port                                           int
}

// Parse reads a config's Host blocks, skipping patterns (Host *,
// Host *.example.com), which aren't servers.
func Parse(r io.Reader) []Host {
	var hosts []Host
	var cur []int // the hosts the current block sets
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v := split(line)
		switch strings.ToLower(k) {
		case "host":
			cur = nil
			for _, alias := range strings.Fields(v) {
				if strings.ContainsAny(alias, "*?!") {
					continue
				}
				hosts = append(hosts, Host{Alias: alias})
				cur = append(cur, len(hosts)-1)
			}
		case "match":
			cur = nil
		default:
			for _, i := range cur {
				set(&hosts[i], strings.ToLower(k), v)
			}
		}
	}
	return hosts
}

func split(line string) (string, string) {
	if i := strings.IndexAny(line, " \t="); i >= 0 {
		return line[:i], strings.Trim(strings.TrimSpace(line[i+1:]), `="`)
	}
	return line, ""
}

func set(h *Host, k, v string) {
	switch k {
	case "hostname":
		h.HostName = v
	case "user":
		h.User = v
	case "port":
		h.Port, _ = strconv.Atoi(v)
	case "identityfile":
		if h.IdentityFile == "" {
			h.IdentityFile = v
		}
	case "proxyjump":
		h.ProxyJump = strings.Split(v, ",")[0]
	}
}

// ReadDefault reads the current user's ~/.ssh/config.
func ReadDefault() ([]Host, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	f, err := os.Open(filepath.Join(home, ".ssh", "config"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Parse(f), nil
}

// Servers turns hosts into SSH servers in group, skipping hosts that are
// already among existing (the same address, port and user). A ProxyJump
// naming another imported alias becomes its jump host.
func Servers(hosts []Host, existing []domain.Server, group string) []domain.Server {
	have := map[string]bool{}
	for _, s := range existing {
		have[s.Address()+"|"+s.Username] = true
	}
	byAlias := map[string]string{}
	var out []domain.Server
	for _, h := range hosts {
		host := h.HostName
		if host == "" {
			host = h.Alias
		}
		s := domain.Server{
			ID: domain.NewID(), Name: h.Alias, Group: group, Protocol: domain.ProtocolSSH,
			Host: host, Port: h.Port, Username: h.User, Auth: domain.AuthAgent,
		}
		if s.Username == "" {
			s.Username = os.Getenv("USER")
		}
		if h.IdentityFile != "" {
			s.Auth, s.KeyPath = domain.AuthKey, h.IdentityFile
		}
		if have[s.Address()+"|"+s.Username] {
			continue
		}
		s.Accent = domain.AccentFor(s.ID)
		byAlias[h.Alias] = s.ID
		out = append(out, s)
	}
	for i, h := range hosts {
		if h.ProxyJump == "" {
			continue
		}
		for j := range out {
			if out[j].Name == hosts[i].Alias {
				out[j].JumpHostID = byAlias[h.ProxyJump]
			}
		}
	}
	return out
}
