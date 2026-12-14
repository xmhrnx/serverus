package settings

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/xmhrnx/giode/v2"
	picker "github.com/xmhrnx/giode/v2/system/files"

	"github.com/xmhrnx/serverus/internal/sshconfig"
	"github.com/xmhrnx/serverus/internal/storage"
	"github.com/xmhrnx/serverus/internal/ui/dialogs"
)

// workspaceTools import servers from ~/.ssh/config and back the whole
// workspace up, encrypted, or restore it.
type workspaceTools struct {
	p        *Page
	importer *giode.ButtonElement
	backup   *giode.ButtonElement
	restore  *giode.ButtonElement
	seal     *dialogs.FormDialog
	unseal   *dialogs.FormDialog
}

// importSSH adds the hosts of ~/.ssh/config that aren't servers yet.
func (w *workspaceTools) importSSH() {
	e := w.p.env
	hosts, err := sshconfig.ReadDefault()
	if err != nil {
		e.Fail("Read ~/.ssh/config", err)
		return
	}
	servers := sshconfig.Servers(hosts, e.Repo.Servers(), "Imported")
	for _, s := range servers {
		if err := e.Repo.SaveServer(s); err != nil {
			e.Fail("Import "+s.Name, err)
			return
		}
	}
	e.Record("", "Import ~/.ssh/config", fmt.Sprintf("%d servers", len(servers)), nil)
	if len(servers) == 0 {
		e.Info("Every host in ~/.ssh/config is already a server")
		return
	}
	e.Success(fmt.Sprintf("Imported %d servers into the Imported group", len(servers)))
}

func (w *workspaceTools) askBackup() {
	e := w.p.env
	w.seal.Show("save", "Back up the workspace", "Servers, snippets, tunnels, settings and saved passwords, encrypted", func(v []string, _ bool) error {
		if v[0] != v[1] {
			return errors.New("the two passphrases differ")
		}
		backup, err := e.Repo.MakeBackup(e.Secrets)
		if err != nil {
			return err
		}
		sealed, err := storage.SealBackup(backup, v[0])
		if err != nil {
			return err
		}
		out, err := picker.Save(context.Background(), e.App, "serverus-"+time.Now().Format("2006-01-02")+".serverus-backup")
		if err != nil {
			return err
		}
		_, err = out.Write(sealed)
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		e.Record("", "Back up the workspace", "", err)
		if err == nil {
			e.App.Post(func() { e.Success("Backed up; keep the passphrase somewhere safe") })
		}
		return err
	})
}

// pickRestore asks for the backup file, then its passphrase.
func (w *workspaceTools) pickRestore() {
	e := w.p.env
	go func() {
		f, err := picker.Open(context.Background(), e.App)
		if err != nil {
			return
		}
		const maxBackup = 64 << 20
		data, err := io.ReadAll(io.LimitReader(f, maxBackup+1))
		err = errors.Join(err, f.Close())
		if err == nil && len(data) > maxBackup {
			err = errors.New("backup exceeds 64 MiB")
		}
		if err != nil {
			e.App.Post(func() { e.Fail("Read the backup", err) })
			return
		}
		e.App.Post(func() {
			w.unseal.Show("upload", "Restore a backup", "Servers with the same IDs are replaced; the rest are added", func(v []string, _ bool) error {
				b, err := storage.OpenBackup(data, v[0])
				if err != nil {
					return err
				}
				n, err := e.Repo.Restore(b, e.Secrets)
				e.Record("", "Restore a backup", fmt.Sprintf("%d servers", n), err)
				if err == nil {
					e.App.Post(func() { e.Success(fmt.Sprintf("Restored %d servers and their passwords", n)) })
				}
				return err
			})
		})
	}()
}
