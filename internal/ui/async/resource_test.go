package async

import (
	"context"
	"testing"
	"testing/synctest"
)

func TestResetDiscardsPendingAndLoadedData(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := NewResource[int](func() {})
		r.Load(func(context.Context) (int, error) { return 1, nil })
		synctest.Wait()
		if v, ok := r.Get(); !ok || v != 1 || r.LoadedAt().IsZero() {
			t.Fatal("initial load missing")
		}
		r.Reload(func(ctx context.Context) (int, error) {
			<-ctx.Done()
			return 2, ctx.Err()
		})
		synctest.Wait()
		r.Reset()
		synctest.Wait()
		if _, ok := r.Get(); ok || r.Loading() || r.Err() != nil || !r.LoadedAt().IsZero() {
			t.Fatal("reset retained data or accepted the canceled load")
		}
	})
}
