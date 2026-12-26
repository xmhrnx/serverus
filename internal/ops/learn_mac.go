package ops

import (
	"context"
	"net"
	"strings"

	"github.com/xmhrnx/serverus/internal/transport"
)

// LearnMAC returns the MAC address of the network card a remote server
// was reached on, from the address in $SSH_CONNECTION, for waking it
// later. It returns "" when it can't tell.
func LearnMAC(ctx context.Context, ex transport.Executor, os string) string {
	if os == "windows" {
		return validMAC(learnWindowsMAC(ctx, ex))
	}
	script := `set -- $SSH_CONNECTION; [ -n "$3" ] || exit 0
for d in /sys/class/net/*; do
  i=${d##*/}
  if ip -o addr show dev "$i" 2>/dev/null | grep -Eq "inet6? $3/"; then cat "$d/address"; exit 0; fi
done`
	if os == "darwin" {
		script = `set -- $SSH_CONNECTION; [ -n "$3" ] || exit 0
for i in $(ifconfig -l); do
  if ifconfig "$i" | grep -Eq "inet6? $3[ %]"; then ifconfig "$i" | awk '/ether /{print $2; exit}'; exit 0; fi
done`
	}
	out, err := run(ctx, ex, "sh -c "+Quote(script))
	if err != nil {
		return ""
	}
	return validMAC(out)
}

// validMAC returns mac in the usual form with colons, "" when it's no
// network card's address.
func validMAC(mac string) string {
	hw, err := net.ParseMAC(strings.TrimSpace(mac))
	if err != nil || len(hw) != 6 || hw.String() == "00:00:00:00:00:00" {
		return ""
	}
	return hw.String()
}
