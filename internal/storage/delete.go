package storage

import (
	"errors"
)

// Delete removes the secret. Deleting a missing secret is not an error.
func (s Secrets) Delete(key string) error {
	if s.Store == nil {
		return nil
	}
	err := s.Store.Delete(key)
	if errors.Is(err, ErrSecretNotFound) {
		return nil
	}
	return err
}

// ForgetServer deletes every secret of a server.
func (s Secrets) ForgetServer(serverID string) error {
	return errors.Join(
		s.Delete(PasswordKey(serverID)),
		s.Delete(PassphraseKey(serverID)),
	)
}
