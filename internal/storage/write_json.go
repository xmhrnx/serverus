package storage

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// writeJSON encodes v to path atomically: it writes a temporary file
// next to it and renames it over the old one, so a crash never leaves a
// half-written workspace behind.
func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(path, data)
}

// writeAtomic replaces a private file only when its complete contents
// have been written and the file has closed successfully.
func writeAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	// CreateTemp opens the file with private permissions (0600).
	_, err = tmp.Write(data)
	if err = errors.Join(err, tmp.Close()); err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	return nil
}
