package storage

import (
	"fmt"
	"slices"
)

// snapshot copies the collections that mutations edit in place. Nested
// values such as tags and dashboard layouts are replaced as a whole.
func (ws Workspace) snapshot() Workspace {
	ws.Servers = slices.Clone(ws.Servers)
	ws.Snippets = slices.Clone(ws.Snippets)
	ws.Tunnels = slices.Clone(ws.Tunnels)
	return ws
}

// mutate publishes a change only after it has been saved.
func (r *Repository) mutate(fn func(ws *Workspace)) error {
	r.mu.Lock()
	next := r.ws.snapshot()
	fn(&next)
	if err := writeJSON(r.path, next); err != nil {
		r.mu.Unlock()
		return fmt.Errorf("save workspace: %w", err)
	}
	r.ws = next
	listeners := slices.Clone(r.listeners)
	r.mu.Unlock()
	for _, l := range listeners {
		l()
	}
	return nil
}
