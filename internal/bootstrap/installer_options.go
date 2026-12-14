package bootstrap

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/storage"
)

// installerOptions are the boxes ticked in the Windows installer, which
// it saves as installer-options.json beside the executable.
type installerOptions struct {
	LaunchAtLogin bool `json:"launch-at-login"`
	MuggleMode    bool `json:"muggle-mode"`
}

// applyInstallerOptions applies the installer's choices on the first
// run after an install. Other platforms have no such file.
func applyInstallerOptions(app *giode.App, repo *storage.Repository) {
	s := repo.Settings()
	if s.InstallerOptionsRead {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "installer-options.json"))
	if err != nil {
		return
	}
	var opts installerOptions
	if err := json.Unmarshal(data, &opts); err != nil {
		log.Printf("installer options: %v", err)
		return
	}
	if opts.LaunchAtLogin {
		if err := app.SetLaunchAtLogin(true); err != nil {
			log.Printf("start at login: %v", err)
		}
	}
	s.MuggleMode = opts.MuggleMode
	s.InstallerOptionsRead = true
	if err := repo.SaveSettings(s); err != nil {
		log.Printf("installer options: %v", err)
	}
}
