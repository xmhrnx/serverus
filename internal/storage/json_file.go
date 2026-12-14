// Package storage persists the workspace (servers, snippets, tunnels,
// settings), known host keys and secrets.
package storage

import (
	"encoding/json"
	"os"
)

// readJSON decodes the file at path into v.
func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
