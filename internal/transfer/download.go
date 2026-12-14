package transfer

import (
	"io"
	"os"
	"path"
	"path/filepath"

	"github.com/xmhrnx/serverus/internal/transport"
)

// DownloadPath queues the download of a remote file or folder into the
// local directory dir, recreating folders.
func (q *Queue) DownloadPath(serverID string, fsys transport.FileSystem, remote transport.FileInfo, remotePath, dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	return q.downloadPath(serverID, fsys, remote, remotePath, root, "")
}

func (q *Queue) downloadPath(serverID string, fsys transport.FileSystem, remote transport.FileInfo, remotePath string, root *os.Root, parent string) error {
	if err := validateName(remote.Name); err != nil {
		return err
	}
	rel := filepath.Join(parent, remote.Name)
	if !remote.IsDir {
		q.Add(downloadJob(serverID, fsys, remotePath, root.Name(), rel, remote.Size))
		return nil
	}
	if err := root.MkdirAll(rel, 0o750); err != nil {
		return err
	}
	entries, err := fsys.ReadDir(remotePath)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsLink && e.IsDir {
			continue // don't follow directory links: they can loop
		}
		if err := q.downloadPath(serverID, fsys, e, path.Join(remotePath, e.Name), root, rel); err != nil {
			return err
		}
	}
	return nil
}

func downloadJob(serverID string, fsys transport.FileSystem, remote, dir, rel string, size int64) *Job {
	return &Job{
		ServerID: serverID, Direction: Download, Name: path.Base(remote),
		From: remote, To: filepath.Join(dir, rel), Size: size,
		OpenSource: func() (io.ReadCloser, error) { return fsys.Open(remote) },
		OpenDest:   func() (io.WriteCloser, error) { return createInRoot(dir, rel) },
	}
}
