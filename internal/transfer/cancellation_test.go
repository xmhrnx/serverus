package transfer

import (
	"io"
	"path/filepath"
	"testing"
	"testing/synctest"

	"github.com/xmhrnx/serverus/internal/transport"
	"github.com/xmhrnx/serverus/internal/transport/local"
)

type trackedStream struct {
	closes int
}

func (s *trackedStream) Read([]byte) (int, error)    { return 0, io.EOF }
func (s *trackedStream) Write(b []byte) (int, error) { return len(b), nil }
func (s *trackedStream) Close() error                { s.closes++; return nil }

func TestCancelBeforeAcquiringSlot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := NewQueue(1, nil)
		q.onChange = func() {
			for _, job := range q.Jobs() {
				q.Cancel(job.ID)
			}
		}
		src, dst := &trackedStream{}, &trackedStream{}
		// Neither job should touch the filesystem.
		q.UploadStream("id", nil, src, "src", 0, "/", nil)
		q.DownloadStream("id", nil, transport.FileInfo{}, "src", dst)
		synctest.Wait()
		for _, j := range q.Jobs() {
			if st := j.Status(); st.State != Canceled || !st.Started.IsZero() {
				t.Errorf("unexpected status: %+v", st)
			}
		}
		if src.closes != 1 || dst.closes != 1 {
			t.Errorf("source closed %d times, destination %d", src.closes, dst.closes)
		}
	})
}

func TestCancelDuringSourceOpen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := NewQueue(1, nil)
		src := &trackedStream{}
		j := &Job{}
		j.OpenSource = func() (io.ReadCloser, error) {
			q.Cancel(j.ID)
			return src, nil
		}
		j.OpenDest = func() (io.WriteCloser, error) {
			t.Error("opened destination after cancellation")
			return nopWriter{}, nil
		}
		q.Add(j)
		synctest.Wait()
		if j.Status().State != Canceled || src.closes != 1 {
			t.Errorf("status = %+v, source closed %d times", j.Status(), src.closes)
		}
	})
}

func TestDownloadStreamSourceOpenFailure(t *testing.T) {
	dst := &trackedStream{}
	q := NewQueue(1, nil)
	q.DownloadStream("id", local.Open(), transport.FileInfo{}, filepath.Join(t.TempDir(), "missing"), dst)
	waitIdle(t, q)
	if st := q.Jobs()[0].Status(); st.State != Failed || st.Err == nil || dst.closes != 1 {
		t.Errorf("status = %+v, destination closed %d times", st, dst.closes)
	}
}
