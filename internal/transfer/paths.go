package transfer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// A directory listing or system file picker supplies one name, never a path.
func validateName(name string) error {
	if name == "." || !filepath.IsLocal(name) || strings.ContainsAny(name, "/\\\x00\r\n") {
		return fmt.Errorf("invalid transfer file name %q", name)
	}
	return nil
}

// Jobs outlive directory enumeration. Resolve every destination inside the
// selected directory when the worker actually opens it, including symlinks.
func createInRoot(dir, rel string) (*os.File, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.OpenFile(rel, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
}
