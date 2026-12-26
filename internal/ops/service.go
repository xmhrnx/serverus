package ops

import (
	"errors"

	"github.com/xmhrnx/serverus/internal/transport"
)

// Service is one systemd service unit, launchd service or Windows
// service, in systemd's terms.
type Service struct {
	Unit        string // "nginx.service", "system/com.openssh.sshd", "W32Time"
	Load        string // loaded, not-found, masked
	Active      string // active, inactive, failed, activating
	Sub         string // running, exited, dead, failed
	Description string
	Enabled     string // enabled, disabled, static, masked, manual; "" when unknown
}

// ServiceAction is something done to a service.
type ServiceAction string

// Services manages systemd units with systemctl, launchd's services on
// macOS and Windows services. OS is the server's, as runtime.GOOS names
// it; "" is Linux.
type Services struct {
	Exec transport.Executor
	OS   string
}

// CanReload reports whether services can be told to read their
// configuration again; Windows has no such request.
func (s Services) CanReload() bool { return s.OS != "windows" }

// ErrNoSystemd is returned on servers without systemd.
var ErrNoSystemd = errors.New("this server doesn't use systemd")

// Running reports whether the service is up.
func (s Service) Running() bool { return s.Active == "active" }

// Failed reports whether the service crashed or didn't start.
func (s Service) Failed() bool { return s.Active == "failed" }

const (
	ServiceStart   ServiceAction = "start"
	ServiceStop    ServiceAction = "stop"
	ServiceRestart ServiceAction = "restart"
	ServiceReload  ServiceAction = "reload"
	ServiceEnable  ServiceAction = "enable"
	ServiceDisable ServiceAction = "disable"
)
