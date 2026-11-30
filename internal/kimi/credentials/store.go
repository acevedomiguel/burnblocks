// Package credentials resolves and stores the Kimi Code token, and redacts
// secrets from anything the user can see. It is read-only with respect to Kimi:
// it never revokes, rotates, or transmits a token itself.
package credentials

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
)

// The Kimi Code provider owns exactly one credential: the token. It is stored
// in the OS keyring under ServiceName/AccountName or, as a fallback, in a
// permission-restricted file. ServiceNameLegacy is the namespace an earlier
// release used; it is read only as a fallback and never written.
const (
	ServiceName       = "burnblocks/kimi"
	ServiceNameLegacy = "kimiburn"
	AccountName       = "token"

	// EnvToken is the generic variable the CLI reads. It wins over the legacy
	// name when both are set.
	EnvToken = "KIMI_TOKEN"
	// EnvTokenLegacy is the original name. It keeps working so an existing
	// setup does not break on upgrade.
	EnvTokenLegacy = "KIMIBURN_TOKEN"
)

// Sentinel errors surfaced by the credential store.
var (
	ErrKeyringUnavailable  = errors.New("credentials: the OS keyring is unavailable")
	ErrKeyringNotFound     = errors.New("credentials: the keyring holds no entry")
	ErrInsecurePermissions = errors.New("credentials: the token file must be readable only by its owner (0600)")
	ErrEmptyToken          = errors.New("credentials: refusing to store an empty token")
	ErrNoTokenFile         = errors.New("credentials: no token file path is configured")
)

// Keyring is the subset of the go-keyring API that the store uses.
type Keyring interface {
	Get(service, user string) (string, error)
	Set(service, user, secret string) error
	Delete(service, user string) error
}

// Options configures a Store. Tests inject a fake keyring and a temp path.
type Options struct {
	Keyring         Keyring
	TokenFile       string
	LegacyTokenFile string
	KeyringEnabled  bool
	Env             map[string]string
}

// Store resolves and persists the Kimi Code token. Only this provider's own
// surfaces are consulted: KIMI_TOKEN, the OS keyring entry, and the restricted
// fallback file. The previous keyring namespace and file are read only as a
// fallback so an existing credential survives the rename.
type Store struct {
	keyring         Keyring
	tokenFile       string
	legacyTokenFile string
	keyringEnabled  bool

	// Env overrides the process environment; nil means os.Getenv.
	Env map[string]string
}

// NewStore builds a store from explicit options.
func NewStore(opts Options) *Store {
	return &Store{
		keyring:         opts.Keyring,
		tokenFile:       opts.TokenFile,
		legacyTokenFile: opts.LegacyTokenFile,
		keyringEnabled:  opts.KeyringEnabled && opts.Keyring != nil,
		Env:             opts.Env,
	}
}

// Resolve returns the token the process should use right now, or "" when none
// is configured. Resolution order is environment, current keyring, current
// fallback file, previous keyring, previous fallback file: the current location
// always wins, and the previous one keeps an existing setup working.
func (s *Store) Resolve(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	// The environment always wins and is never persisted.
	if token := s.tokenFromEnv(); token != "" {
		return token, nil
	}

	if token := s.fromKeyring(ServiceName); token != "" {
		return token, nil
	}
	if token, err := readSecretFile(s.tokenFile); err != nil || token != "" {
		return token, err
	}

	if token := s.fromKeyring(ServiceNameLegacy); token != "" {
		return token, nil
	}
	return readSecretFile(s.legacyTokenFile)
}

// fromKeyring returns the trimmed token stored under service, or "" when the
// keyring is disabled, unreachable, or holds nothing.
func (s *Store) fromKeyring(service string) string {
	if !s.keyringEnabled {
		return ""
	}
	v, err := s.keyring.Get(service, AccountName)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(v)
}

// EnvironmentToken returns the token supplied by the environment, or "". It
// lets setup explain that the environment wins without persisting it.
func (s *Store) EnvironmentToken() string { return s.tokenFromEnv() }

// tokenFromEnv reads the generic variable first and falls back to the legacy
// name, so both keep working.
func (s *Store) tokenFromEnv() string {
	if v := s.lookupEnv(EnvToken); v != "" {
		return v
	}
	return s.lookupEnv(EnvTokenLegacy)
}

// Save persists the token to the keyring, falling back to a 0600 file only
// when the keyring is disabled or unavailable. Because resolution prefers the
// keyring over the file, a backend transition must never leave two different
// tokens readable: a successful keyring save clears the old file, and a file
// fallback is refused while an older keyring entry still survives. A save also
// clears the previous locations so a replaced token cannot resurface there.
func (s *Store) Save(ctx context.Context, token string) error {
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		return ErrEmptyToken
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	if s.keyringEnabled {
		if err := s.keyring.Set(ServiceName, AccountName, trimmed); err == nil {
			// The keyring now wins resolution, so a leftover fallback file would
			// resurrect the previous token if the keyring later went away. Clear
			// the current and the previous files, and drop the previous keyring
			// entry so it cannot resurface either.
			if err := s.removeStaleFiles(); err != nil {
				return err
			}
			s.clearLegacyKeyring()
			return nil
		}
		// The keyring could not take the token. Falling back to the file is safe
		// only when no older keyring entry survives, since that entry would keep
		// winning resolution over the file we are about to write.
		if s.keyringHoldsToken(ServiceName) {
			if err := s.keyring.Delete(ServiceName, AccountName); err != nil && !errors.Is(err, ErrKeyringNotFound) {
				return fmt.Errorf("credentials: the keyring still holds a previous token: %w", err)
			}
		}
	} else if s.keyring != nil {
		// The keyring is disabled by configuration, yet an entry from an earlier
		// run would still outrank the file. Clearing it is best effort: the file
		// save must not depend on keyring availability.
		_ = s.keyring.Delete(ServiceName, AccountName)
	}

	if s.tokenFile == "" {
		return ErrNoTokenFile
	}
	if err := writeSecretFile(s.tokenFile, trimmed); err != nil {
		return err
	}
	// The current file now holds the token, so the previous locations are stale.
	if err := s.removeLegacyFile(); err != nil {
		return err
	}
	s.clearLegacyKeyring()
	return nil
}

// keyringHoldsToken reports whether the keyring currently stores a token under
// service. A keyring that cannot be read counts as holding none, which keeps
// the documented file fallback available when the keyring is simply
// unreachable.
func (s *Store) keyringHoldsToken(service string) bool {
	if s.keyring == nil {
		return false
	}
	v, err := s.keyring.Get(service, AccountName)
	return err == nil && strings.TrimSpace(v) != ""
}

// removeStaleFiles deletes the current and previous fallback files that a
// keyring save has superseded. A failure is reported rather than swallowed: a
// file that survives would resurrect the replaced token if the keyring later
// became unavailable.
func (s *Store) removeStaleFiles() error {
	var failures []error
	for _, path := range []string{s.tokenFile, s.legacyTokenFile} {
		if path == "" {
			continue
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			failures = append(failures, fmt.Errorf("credentials: remove superseded token file %s: %w", path, err))
		}
	}
	return errors.Join(failures...)
}

// removeLegacyFile deletes the previous fallback file once the current one holds
// the token.
func (s *Store) removeLegacyFile() error {
	if s.legacyTokenFile == "" {
		return nil
	}
	if err := os.Remove(s.legacyTokenFile); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("credentials: remove superseded token file %s: %w", s.legacyTokenFile, err)
	}
	return nil
}

// clearLegacyKeyring drops the previous keyring entry once the current location
// holds the token. It is best effort: the keyring may be disabled or
// unreachable, and the current location already wins resolution, so a leftover
// entry is not worth failing a successful save over.
func (s *Store) clearLegacyKeyring() {
	if s.keyring == nil {
		return
	}
	_ = s.keyring.Delete(ServiceNameLegacy, AccountName)
}

// Logout removes only this provider's credentials: both keyring namespaces and
// both fallback token files. Cache and configuration are never touched. It
// always attempts the keyring entries, even when the `keyring` preference is
// disabled, so flipping that setting cannot strand a previously stored token.
func (s *Store) Logout(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	var failures []error
	if s.keyring != nil {
		// Not-found means there is nothing to remove, which is the expected
		// state. Any other failure means a stored credential may survive, so it
		// is reported instead of being reported as success.
		for _, service := range []string{ServiceName, ServiceNameLegacy} {
			err := s.keyring.Delete(service, AccountName)
			if err != nil && !errors.Is(err, ErrKeyringNotFound) {
				failures = append(failures, fmt.Errorf("credentials: remove keyring entry %s: %w", service, err))
			}
		}
	}
	for _, path := range []string{s.tokenFile, s.legacyTokenFile} {
		if path == "" {
			continue
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			failures = append(failures, fmt.Errorf("credentials: remove %s: %w", path, err))
		}
	}
	return errors.Join(failures...)
}

func (s *Store) lookupEnv(key string) string {
	if s.Env != nil {
		return strings.TrimSpace(s.Env[key])
	}
	return strings.TrimSpace(os.Getenv(key))
}
