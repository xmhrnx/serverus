package storage

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"slices"

	"golang.org/x/crypto/scrypt"
)

// Backup is the whole workspace and the passwords and passphrases saved
// in the keychain, for moving Serverus to another computer.
type Backup struct {
	Workspace Workspace         `json:"workspace"`
	Secrets   map[string]string `json:"secrets"`
}

// backupMagic starts every backup file.
var backupMagic = []byte("SERVERUS-BACKUP-1\n")

// ErrWrongPassphrase is returned for a backup that doesn't open with
// the passphrase given (or isn't a backup).
var ErrWrongPassphrase = errors.New("the passphrase is wrong, or the file isn't a Serverus backup")

// key derives the backup key from a passphrase with scrypt.
func key(passphrase string, salt []byte) ([]byte, error) {
	return scrypt.Key([]byte(passphrase), salt, 1<<15, 8, 1, 32)
}

// SealBackup encrypts b with passphrase: scrypt and AES-256-GCM.
func SealBackup(b Backup, passphrase string) ([]byte, error) {
	if len(passphrase) < 8 {
		return nil, errors.New("use a passphrase of at least 8 characters")
	}
	plain, err := json.Marshal(b)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	nonce := make([]byte, 12)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	k, err := key(passphrase, salt)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	out := slices.Concat(backupMagic, salt, nonce)
	return gcm.Seal(out, nonce, plain, backupMagic), nil
}

// OpenBackup decrypts a sealed backup.
func OpenBackup(data []byte, passphrase string) (Backup, error) {
	if !bytes.HasPrefix(data, backupMagic) || len(data) < len(backupMagic)+28 {
		return Backup{}, ErrWrongPassphrase
	}
	rest := data[len(backupMagic):]
	salt, nonce, sealed := rest[:16], rest[16:28], rest[28:]
	k, err := key(passphrase, salt)
	if err != nil {
		return Backup{}, err
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return Backup{}, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return Backup{}, err
	}
	plain, err := gcm.Open(nil, nonce, sealed, backupMagic)
	if err != nil {
		return Backup{}, ErrWrongPassphrase
	}
	var b Backup
	if err := json.Unmarshal(plain, &b); err != nil {
		return Backup{}, ErrWrongPassphrase
	}
	return b, nil
}

// MakeBackup gathers the workspace and every server's saved password and
// passphrase.
func (r *Repository) MakeBackup(secrets Secrets) Backup {
	r.mu.RLock()
	ws := r.ws
	ws.Servers = slices.Clone(r.ws.Servers)
	ws.Snippets = slices.Clone(r.ws.Snippets)
	ws.Tunnels = slices.Clone(r.ws.Tunnels)
	r.mu.RUnlock()
	b := Backup{Workspace: ws, Secrets: map[string]string{}}
	for _, s := range ws.Servers {
		for _, k := range []string{PasswordKey(s.ID), PassphraseKey(s.ID)} {
			if v := secrets.Get(k); v != "" {
				b.Secrets[k] = v
			}
		}
	}
	return b
}

// Restore merges a backup into the workspace: its servers, snippets and
// tunnels are added, or replace the ones with the same IDs, its settings
// replace these, and its passwords go back into the keychain. It
// returns how many servers were added or updated.
func (r *Repository) Restore(b Backup, secrets Secrets) (int, error) {
	err := r.mutate(func(ws *Workspace) {
		ws.Servers = mergeByID(ws.Servers, b.Workspace.Servers, func(s domainServer) string { return s.ID })
		ws.Snippets = mergeByID(ws.Snippets, b.Workspace.Snippets, func(s domainSnippet) string { return s.ID })
		ws.Tunnels = mergeByID(ws.Tunnels, b.Workspace.Tunnels, func(t domainTunnel) string { return t.ID })
		ws.Settings = b.Workspace.Settings.Normalized()
		splitSharedDashboard(ws) // a backup from before layouts were per server
	})
	if err != nil {
		return 0, err
	}
	var firstErr error
	for k, v := range b.Secrets {
		if err := secrets.Set(k, v); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return len(b.Workspace.Servers), firstErr
}

// mergeByID replaces items of base with the same ID in add, and appends
// the rest.
func mergeByID[T any](base, add []T, id func(T) string) []T {
	out := slices.Clone(base)
	for _, a := range add {
		i := slices.IndexFunc(out, func(b T) bool { return id(b) == id(a) })
		if i >= 0 {
			out[i] = a
		} else {
			out = append(out, a)
		}
	}
	return out
}
