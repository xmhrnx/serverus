package transfer

import (
	"context"
	"io"
	"os"
)

// run copies source to destination, counting bytes as they go.
func (j *Job) run(ctx context.Context) (err error) {
	defer func() {
		if closeErr := j.closeStreams(); err == nil {
			err = closeErr
		}
	}()
	if err := ctx.Err(); err != nil {
		return err
	}
	if j.src == nil {
		src, err := j.OpenSource()
		if err != nil {
			return err
		}
		j.src = src
	}
	// Opening the source can block. Avoid truncating the destination
	// if cancellation happened while we waited.
	if err := ctx.Err(); err != nil {
		return err
	}
	if j.dst == nil {
		dst, err := j.OpenDest()
		if err != nil {
			return err
		}
		j.dst = dst
	}
	return j.copy(ctx, j.dst, j.src)
}

func (j *Job) closeStreams() error {
	var err error
	if j.dst != nil {
		err = j.dst.Close()
		j.dst = nil
	}
	if j.src != nil {
		if closeErr := j.src.Close(); err == nil {
			err = closeErr
		}
		j.src = nil
	}
	return err
}

// copy moves src to dst through whichever side can pipeline: an SFTP
// file sends many requests at once from ReadFrom and WriteTo, where a
// plain 32 KB copy waits a round trip for every chunk.
func (j *Job) copy(ctx context.Context, dst io.Writer, src io.Reader) error {
	_, srcIsLocal := src.(*os.File)
	_, dstIsLocal := dst.(*os.File)
	if wt, ok := src.(io.WriterTo); ok && !srcIsLocal {
		_, err := wt.WriteTo(&countingWriter{w: dst, n: &j.done, ctx: ctx})
		return err
	}
	if rf, ok := dst.(io.ReaderFrom); ok && !dstIsLocal {
		_, err := rf.ReadFrom(&countingReader{r: src, n: &j.done, ctx: ctx, size: j.Size})
		return err
	}
	_, err := io.Copy(&countingWriter{w: dst, n: &j.done, ctx: ctx}, src)
	return err
}
