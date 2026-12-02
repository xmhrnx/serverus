package storage

import (
	"errors"
	"testing"

	"github.com/xmhrnx/serverus/internal/domain"
)

func TestBackupRoundTrip(t *testing.T) {
	src, _ := OpenRepository(t.TempDir())
	srv := domain.Server{ID: "s1", Name: "web", Protocol: domain.ProtocolSSH, Host: "web.example.com", Username: "root"}
	_ = src.SaveServer(srv)
	srcSecrets := Secrets{Store: mapStore{}}
	_ = srcSecrets.Set(PasswordKey("s1"), "hunter22")

	sealed, err := SealBackup(src.MakeBackup(srcSecrets), "correct horse")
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
	dst, _ := OpenRepository(t.TempDir())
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
	_, _ = dst.Restore(b, dstSecrets)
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
