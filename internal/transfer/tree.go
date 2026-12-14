package transfer

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/xmhrnx/serverus/internal/transport"
)

// UploadPath queues the upload of a local file or folder into the
// remote directory dir. Folders are created on the server and their
// files queued one by one.
func (q *Queue) UploadPath(serverID string, fsys transport.FileSystem, localPath, dir string, onDone func()) error {
	name := filepath.Base(localPath)
	if err := validateName(name); err != nil {
		return err
	}
	info, err := os.Lstat(localPath)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("cannot upload %q: select a regular file or directory", name)
		}
		q.Add(uploadJob(serverID, fsys, filepath.Dir(localPath), name, path.Join(dir, name), info.Size(), onDone))
		return nil
	}
	root := path.Join(dir, name)
	return filepath.WalkDir(localPath, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := validateName(d.Name()); err != nil {
			return err
		}
		rel, err := filepath.Rel(localPath, p)
		if err != nil {
			return err
		}
		remote := path.Join(root, filepath.ToSlash(rel))
		if d.IsDir() {
			if err := fsys.Mkdir(remote); err != nil {
				if existing, serr := fsys.Stat(remote); serr != nil || !existing.IsDir || existing.IsLink {
					return err
				}
			}
			return nil
		}
		// Folder uploads should never follow links into unrelated files
		// or wait on a device or pipe.
		if !d.Type().IsRegular() {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		q.Add(uploadJob(serverID, fsys, localPath, rel, remote, fi.Size(), onDone))
		return nil
	})
}
