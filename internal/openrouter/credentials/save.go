package credentials

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (s *Store) pathFor(kind Kind) string {
	switch kind {
	case KindManagement:
		return s.managementTokenFile
	case KindAPIKey:
		return s.apiKeyFile
	default:
		return ""
	}
}

// legacyPathFor returns the previous fallback file for a slot, read only.
func (s *Store) legacyPathFor(kind Kind) string {
	switch kind {
	case KindManagement:
		return s.legacyManagementTokenFile
	case KindAPIKey:
		return s.legacyAPIKeyFile
	default:
		return ""
	}
}

// Save persists a secret to the keyring, falling back to a 0600 file only when
// the keyring is disabled or cannot take the write.
//
// Resolution reads the keyring before the file, so a successful save also
// clears the other backend. Leaving a stale value behind would let a later
// resolve silently return the credential that was just replaced instead of the
// one that was saved.
//
// The fallback is cleared before the keyring is written, so a fallback that
// cannot be cleared aborts with neither backend changed and the reported
// failure stays true. Clearing it also proves the directory is writable, which
// leaves the rewrite below to fail only on a full disk or an exhausted quota,
// and only while the keyring is unreadable too.
func (s *Store) Save(ctx context.Context, kind Kind, secret string) error {
	trimmed := strings.TrimSpace(secret)
	if trimmed == "" {
		return ErrEmptySecret
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	if !s.keyringEnabled {
		// The keyring is disabled, so NewStore may hold no handle to it and its
		// entry cannot be cleared here. The file is authoritative while the
		// keyring stays off; an entry stored there earlier is left alone and can
		// resurface if the keyring is switched back on.
		if err := s.writeFallback(kind, trimmed); err != nil {
			return err
		}
		return s.clearLegacy(kind)
	}

	// Clear the fallback before anything else. If it cannot be removed the save
	// aborts with neither backend changed, so the error the caller reports is
	// true: reporting "not saved" while the keyring already held the new value
	// would leave the running session and the store disagreeing.
	if err := s.removeFallback(kind); err != nil {
		return err
	}
	if s.keyring.Set(ServiceName, string(kind), trimmed) == nil {
		return s.clearLegacy(kind)
	}

	// The keyring could not take the write, so the file is authoritative. It
	// has to be rewritten, and the keyring entry cleared so it cannot shadow
	// the file at the next resolve.
	if err := s.writeFallback(kind, trimmed); err != nil {
		return err
	}
	if err := s.clearStaleKeyring(kind); err != nil {
		return err
	}
	return s.clearLegacy(kind)
}

// clearLegacy removes a superseded credential from the previous locations once
// the current one holds it, so it cannot resurface if the current location is
// later removed. The keyring delete is best effort: the keyring may be disabled
// or unreachable, and the current location already wins resolution. A previous
// fallback file that cannot be removed is reported.
func (s *Store) clearLegacy(kind Kind) error {
	if s.keyring != nil {
		_ = s.keyring.Delete(ServiceNameLegacy, string(kind))
	}
	path := s.legacyPathFor(kind)
	if path == "" {
		return nil
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("credentials: remove superseded fallback %s: %w", path, err)
	}
	return nil
}

// removeFallback deletes the fallback file so a value replaced in the keyring
// cannot shadow it if the keyring later becomes unavailable. A missing file is
// not an error.
func (s *Store) removeFallback(kind Kind) error {
	path := s.pathFor(kind)
	if path == "" {
		return nil
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("credentials: remove stale fallback %s: %w", path, err)
	}
	return nil
}

// writeFallback stores the secret in the permission-restricted file.
func (s *Store) writeFallback(kind Kind, secret string) error {
	path := s.pathFor(kind)
	if path == "" {
		return fmt.Errorf("credentials: no file path configured for %s", kind)
	}
	return writeSecretFile(path, secret)
}

// clearStaleKeyring removes the keyring entry after the value was written to
// the fallback file. Resolution prefers a readable keyring entry, so one that
// survived the delete would shadow the file; that is reported as a failure
// rather than a success that will not take effect. The OS keyring reports every
// failure as "unavailable", so the entry is probed rather than inspected.
func (s *Store) clearStaleKeyring(kind Kind) error {
	if err := s.keyring.Delete(ServiceName, string(kind)); err != nil {
		if _, getErr := s.keyring.Get(ServiceName, string(kind)); getErr == nil {
			return fmt.Errorf("credentials: could not replace the stale %s entry in the OS keyring", kind)
		}
	}
	return nil
}

func writeSecretFile(path, secret string) error {
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("credentials: create directory: %w", err)
		}
	}
	// An existing file keeps its old mode, so replace it to guarantee 0600.
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("credentials: replace %s: %w", path, err)
	}
	if err := os.WriteFile(path, []byte(secret), 0o600); err != nil {
		return fmt.Errorf("credentials: write %s: %w", path, err)
	}
	return nil
}

// Logout removes only this provider's keyring entries and fallback files, from
// both the current and the previous namespaces. It attempts the keyring
// whenever a handle exists, even when the `keyring` preference is disabled, so
// flipping that setting cannot strand a stored credential.
func (s *Store) Logout(ctx context.Context) error {
	var failures []error

	if s.keyring != nil {
		for _, kind := range []Kind{KindManagement, KindAPIKey} {
			for _, service := range []string{ServiceName, ServiceNameLegacy} {
				err := s.keyring.Delete(service, string(kind))
				if err != nil && !errors.Is(err, ErrKeyringUnavailable) {
					failures = append(failures, fmt.Errorf("credentials: remove %s from keyring: %w", kind, err))
				}
			}
		}
	}

	for _, path := range []string{s.managementTokenFile, s.apiKeyFile, s.legacyManagementTokenFile, s.legacyAPIKeyFile} {
		if path == "" {
			continue
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			failures = append(failures, fmt.Errorf("credentials: remove %s: %w", path, err))
		}
	}

	return errors.Join(failures...)
}
