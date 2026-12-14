package storage

import (
	"errors"
	"testing"
)

type mapStore map[string][]byte

func (m mapStore) Get(k string) ([]byte, error) {
	v, ok := m[k]
	if !ok {
		return nil, ErrSecretNotFound
	}
	return v, nil
}

func (m mapStore) Set(k string, v []byte) error { m[k] = v; return nil }

func (m mapStore) Delete(k string) error {
	if _, ok := m[k]; !ok {
		return ErrSecretNotFound
	}
	delete(m, k)
	return nil
}

func TestSecrets(t *testing.T) {
	s := Secrets{Store: mapStore{}}
	if err := s.Set(PasswordKey("a"), "pw"); err != nil {
		t.Fatal(err)
	}
	if s.Get(PasswordKey("a")) != "pw" {
		t.Fatal("stored password not returned")
	}
	if err := s.ForgetServer("a"); err != nil {
		t.Fatal(err)
	}
	if s.Get(PasswordKey("a")) != "" {
		t.Fatal("forgotten password still returned")
	}
	if err := s.Delete("missing"); err != nil {
		t.Fatalf("deleting a missing secret: %v", err)
	}
}

type lockedStore struct {
	mapStore
	err error
}

func (s lockedStore) Get(string) ([]byte, error) { return nil, s.err }

func (s lockedStore) Delete(key string) error {
	if key == PasswordKey("web") {
		return s.err
	}
	return s.mapStore.Delete(key)
}

func TestForgetServerAttemptsBothCredentials(t *testing.T) {
	store := lockedStore{mapStore{PassphraseKey("web"): []byte("saved")}, errors.New("locked")}
	s := Secrets{Store: store}
	if err := s.ForgetServer("web"); !errors.Is(err, store.err) {
		t.Fatalf("expected keychain error, got %v", err)
	}
	if _, ok := store.mapStore[PassphraseKey("web")]; ok {
		t.Fatal("passphrase deletion skipped after failed password deletion")
	}
}
