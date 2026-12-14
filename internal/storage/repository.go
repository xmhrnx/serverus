package storage

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"sync"

	"github.com/xmhrnx/serverus/internal/domain"
)

// Repository is the saved workspace. It's safe for concurrent use; every
// change is written to disk before the method returns.
type Repository struct {
	mu        sync.RWMutex
	path      string
	ws        Workspace
	listeners []func()
}

// OpenRepository loads the workspace from dir, creating a starter one
// when there is none yet.
func OpenRepository(dir string) (*Repository, error) {
	r := &Repository{path: filepath.Join(dir, "workspace.json")}
	ws := Workspace{}
	err := readJSON(r.path, &ws)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		ws = newWorkspace()
		if err := writeJSON(r.path, ws); err != nil {
			return nil, fmt.Errorf("create workspace: %w", err)
		}
	case err != nil:
		return nil, fmt.Errorf("read workspace: %w", err)
	case ws.Version != workspaceVersion:
		return nil, fmt.Errorf("unsupported workspace version %d", ws.Version)
	}
	ws.Settings = ws.Settings.Normalized()
	if splitSharedDashboard(&ws) {
		if err := writeJSON(r.path, ws); err != nil {
			return nil, fmt.Errorf("save workspace: %w", err)
		}
	}
	r.ws = ws
	return r, nil
}

// splitSharedDashboard gives every server its own copy of the overview
// layout older versions shared by all of them, and reports whether
// there was one.
func splitSharedDashboard(ws *Workspace) bool {
	shared, ok := ws.Settings.Dashboards[domain.DashboardShared]
	if !ok {
		return false
	}
	boards := maps.Clone(ws.Settings.Dashboards)
	delete(boards, domain.DashboardShared)
	for _, s := range ws.Servers {
		if name := domain.ServerDashboard(s.ID); boards[name] == nil {
			boards[name] = slices.Clone(shared)
		}
	}
	ws.Settings.Dashboards = boards
	return true
}

// OnChange registers fn to run after every saved change.
func (r *Repository) OnChange(fn func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.listeners = append(r.listeners, fn)
}
