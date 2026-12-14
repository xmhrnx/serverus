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
