package transfer

import (
	"io"
	"os"
	"path"
	"path/filepath"

	"github.com/xmhrnx/serverus/internal/transport"
)

func uploadJob(serverID string, fsys transport.FileSystem, dir, rel, remote string, size int64, onDone func()) *Job {
	return &Job{
		ServerID: serverID, Direction: Upload, Name: path.Base(remote),
		From: filepath.Join(dir, rel), To: remote, Size: size,
		OpenSource: func() (io.ReadCloser, error) { return os.OpenInRoot(dir, rel) },
		OpenDest:   func() (io.WriteCloser, error) { return fsys.Create(remote) },
		OnDone:     onDone,
	}
}

// UploadStream queues the upload of an already open stream (a file
// picked on a phone, which has no path).
func (q *Queue) UploadStream(serverID string, fsys transport.FileSystem, r io.ReadCloser, name string, size int64, dir string, onDone func()) {
	remote := path.Join(dir, name)
	q.Add(&Job{
		ServerID: serverID, Direction: Upload, Name: name, From: name, To: remote, Size: size,
		src: r,
		OpenDest: func() (io.WriteCloser, error) {
			if err := validateName(name); err != nil {
				return nil, err
			}
			return fsys.Create(remote)
		},
		OnDone: onDone,
	})
}
