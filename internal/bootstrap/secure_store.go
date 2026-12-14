package bootstrap

import (
	"errors"

	"github.com/xmhrnx/giode/v2/system/securestore"

	"github.com/xmhrnx/serverus/internal/storage"
)

// secureStore adapts giode's keychain access to storage.SecretStore.
type secureStore struct{}

func (secureStore) Get(key string) ([]byte, error) {
	v, err := securestore.Get(key)
	if errors.Is(err, securestore.ErrNotFound) {
		return nil, storage.ErrSecretNotFound
	}
	return v, err
}

func (secureStore) Set(key string, value []byte) error { return securestore.Set(key, value) }

func (secureStore) Delete(key string) error {
	err := securestore.Delete(key)
	if errors.Is(err, securestore.ErrNotFound) {
		return storage.ErrSecretNotFound
	}
	return err
}
