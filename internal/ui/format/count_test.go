package format

import "testing"

func TestCount(t *testing.T) {
	for _, tt := range []struct {
		n    int
		want string
	}{{0, "0 servers"}, {1, "1 server"}, {2, "2 servers"}} {
		t.Run(tt.want, func(t *testing.T) {
			if got := Count(tt.n, "server", "servers"); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
