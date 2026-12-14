package storage

import (
	"errors"
	"testing"

	"github.com/xmhrnx/serverus/internal/domain"
)

func TestBackupRoundTrip(t *testing.T) {
	src, err := OpenRepository(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	srv := domain.Server{ID: "s1", Name: "web", Protocol: domain.ProtocolSSH, Host: "web.example.com", Username: "root"}
	if err := src.SaveServer(srv); err != nil {
		t.Fatal(err)
	}
	srcSecrets := Secrets{Store: mapStore{}}
	if err := srcSecrets.Set(PasswordKey("s1"), "hunter22"); err != nil {
		t.Fatal(err)
	}

	backup, err := src.MakeBackup(srcSecrets)
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := SealBackup(backup, "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := OpenBackup(sealed, "wrong horse"); !errors.Is(err, ErrWrongPassphrase) {
		t.Fatalf("wrong passphrase: %v", err)
	}
	b, err := OpenBackup(sealed, "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	dst, err := OpenRepository(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dstSecrets := Secrets{Store: mapStore{}}
	if _, err := dst.Restore(b, dstSecrets); err != nil {
		t.Fatal(err)
	}
	if got, ok := dst.Server("s1"); !ok || got.Host != "web.example.com" {
		t.Fatalf("server %+v", got)
	}
	if dstSecrets.Get(PasswordKey("s1")) != "hunter22" {
		t.Fatal("password not restored")
	}
	// Restoring again replaces rather than duplicates.
	if _, err := dst.Restore(b, dstSecrets); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, s := range dst.Servers() {
		if s.ID == "s1" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d copies", n)
	}
}

func TestMakeBackupReportsKeychainError(t *testing.T) {
	r, err := OpenRepository(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := r.SaveServer(domain.Server{ID: "web", Name: "web"}); err != nil {
		t.Fatal(err)
	}
	store := lockedStore{err: errors.New("locked")}
	if _, err := r.MakeBackup(Secrets{Store: store}); !errors.Is(err, store.err) {
		t.Fatalf("expected keychain error, got %v", err)
	}
}
