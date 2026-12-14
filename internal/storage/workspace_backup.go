package storage

import (
	"errors"
	"fmt"
	"slices"

	"github.com/xmhrnx/serverus/internal/domain"
)

// MakeBackup gathers the workspace and every server's saved password and
// passphrase.
func (r *Repository) MakeBackup(secrets Secrets) (Backup, error) {
	r.mu.RLock()
	ws := r.ws.snapshot()
	r.mu.RUnlock()
	b := Backup{Workspace: ws, Secrets: map[string]string{}}
	for _, s := range ws.Servers {
		for _, k := range []string{PasswordKey(s.ID), PassphraseKey(s.ID)} {
			v, err := secrets.lookup(k)
			if err != nil {
				return Backup{}, fmt.Errorf("read saved credentials for %s: %w", s.Name, err)
			}
			if v != "" {
				b.Secrets[k] = v
			}
		}
	}
	return b, nil
}

// Restore merges a backup into the workspace: its servers, snippets and
// tunnels are added, or replace the ones with the same IDs, its settings
// replace these, and its passwords go back into the keychain. It
// returns how many servers were added or updated.
func (r *Repository) Restore(b Backup, secrets Secrets) (int, error) {
	err := r.mutate(func(ws *Workspace) {
		ws.Servers = mergeByID(ws.Servers, b.Workspace.Servers, func(s domain.Server) string { return s.ID })
		ws.Snippets = mergeByID(ws.Snippets, b.Workspace.Snippets, func(s domain.Snippet) string { return s.ID })
		ws.Tunnels = mergeByID(ws.Tunnels, b.Workspace.Tunnels, func(t domain.Tunnel) string { return t.ID })
		ws.Settings = b.Workspace.Settings.Normalized()
		splitSharedDashboard(ws) // a backup from before layouts were per server
	})
	if err != nil {
		return 0, err
	}
	var storeErr error
	for k, v := range b.Secrets {
		if err := secrets.Set(k, v); err != nil {
			storeErr = errors.Join(storeErr, fmt.Errorf("restore saved credential: %w", err))
		}
	}
	return len(b.Workspace.Servers), storeErr
}

// mergeByID replaces items of out with the same ID in add, and appends
// the rest.
func mergeByID[T any](out, add []T, id func(T) string) []T {
	for _, a := range add {
		i := slices.IndexFunc(out, func(b T) bool { return id(b) == id(a) })
		if i >= 0 {
			out[i] = a
		} else {
			out = append(out, a)
		}
	}
	return out
}
