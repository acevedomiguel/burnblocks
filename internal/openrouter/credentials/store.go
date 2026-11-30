package credentials

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
)

// Sentinel errors surfaced by the credential store.
var (
	ErrKeyringUnavailable  = errors.New("credentials: the OS keyring is unavailable")
	ErrInsecurePermissions = errors.New("credentials: the fallback file must be readable only by its owner (0600)")
	ErrNoManagementKey     = errors.New("credentials: no management API key is configured")
	ErrEmptySecret         = errors.New("credentials: refusing to store an empty secret")
)

// Kind identifies a credential slot.
type Kind string

// Supported credential slots.
const (
	KindManagement Kind = "management"
	KindAPIKey     Kind = "api-key"
)

// ServiceName is the current keyring service namespace. ServiceNameLegacy is
// the namespace an earlier release used; it is read only as a fallback and
// never written.
const (
	ServiceName       = "burnblocks/openrouter"
	ServiceNameLegacy = "routeburn"
)

// Environment variables the CLI reads credentials from. The generic name wins
// when both it and the legacy name are set; the legacy name keeps working so an
// existing setup does not break on upgrade.
const (
	EnvManagementKey       = "OPENROUTER_MANAGEMENT_KEY"
	EnvManagementKeyLegacy = "ROUTEBURN_MANAGEMENT_KEY"
	EnvAPIKey              = "OPENROUTER_API_KEY"
	EnvAPIKeyLegacy        = "ROUTEBURN_API_KEY"
	// EnvOpenRouterKey is the standard OpenRouter variable, kept as an alias so
	// callers that referenced it keep compiling.
	EnvOpenRouterKey = EnvAPIKey
)

// Keyring is the subset of the go-keyring API that the store uses.
type Keyring interface {
	Get(service, user string) (string, error)
	Set(service, user, secret string) error
	Delete(service, user string) error
}

// Creds is the resolved credential pair.
type Creds struct {
	Management string
	APIKey     string
}

// HasManagement reports whether a management key is available.
func (c Creds) HasManagement() bool { return strings.TrimSpace(c.Management) != "" }

// HasAPIKey reports whether a regular API key is available.
func (c Creds) HasAPIKey() bool { return strings.TrimSpace(c.APIKey) != "" }

// Redacted describes which credentials exist without revealing them.
func (c Creds) Redacted() string {
	return fmt.Sprintf("management=%t api_key=%t", c.HasManagement(), c.HasAPIKey())
}

// Options configures a Store. Tests inject a fake keyring and temp paths.
type Options struct {
	Keyring                   Keyring
	ManagementTokenFile       string
	APIKeyFile                string
	LegacyManagementTokenFile string
	LegacyAPIKeyFile          string
	KeyringEnabled            bool
	Env                       map[string]string
}

// Store resolves and persists credentials in the documented order:
// environment, current keyring, current permission-restricted file, previous
// keyring, previous file. The previous locations are read only, so an existing
// credential survives the rename.
type Store struct {
	keyring                   Keyring
	managementTokenFile       string
	apiKeyFile                string
	legacyManagementTokenFile string
	legacyAPIKeyFile          string
	keyringEnabled            bool

	// Env overrides the process environment; nil means os.Getenv.
	Env map[string]string
}

// NewStore builds a store from explicit options.
func NewStore(opts Options) *Store {
	return &Store{
		keyring:                   opts.Keyring,
		managementTokenFile:       opts.ManagementTokenFile,
		apiKeyFile:                opts.APIKeyFile,
		legacyManagementTokenFile: opts.LegacyManagementTokenFile,
		legacyAPIKeyFile:          opts.LegacyAPIKeyFile,
		keyringEnabled:            opts.KeyringEnabled && opts.Keyring != nil,
		Env:                       opts.Env,
	}
}

func (s *Store) lookupEnv(key string) string {
	if s.Env != nil {
		return strings.TrimSpace(s.Env[key])
	}
	return strings.TrimSpace(os.Getenv(key))
}

// ManagementFromEnvironment reports whether the environment supplies the
// management key. An environment credential wins over any stored value and is
// never persisted, so an in-app replacement cannot take effect until it is
// unset. It never returns the secret itself.
func (s *Store) ManagementFromEnvironment() bool {
	return s.managementFromEnv() != ""
}

// managementFromEnv reads the generic variable first and falls back to the
// legacy name.
func (s *Store) managementFromEnv() string {
	if v := s.lookupEnv(EnvManagementKey); v != "" {
		return v
	}
	return s.lookupEnv(EnvManagementKeyLegacy)
}

// apiKeyFromEnv reads the generic variable first and falls back to the legacy
// name.
func (s *Store) apiKeyFromEnv() string {
	if v := s.lookupEnv(EnvAPIKey); v != "" {
		return v
	}
	return s.lookupEnv(EnvAPIKeyLegacy)
}

// Resolve returns every credential the process can use right now. A missing
// management key is not an error here; callers decide how to react.
func (s *Store) Resolve(ctx context.Context) (Creds, error) {
	var creds Creds

	// Environment always wins and is never persisted.
	creds.Management = s.managementFromEnv()
	creds.APIKey = s.apiKeyFromEnv()

	management, err := s.load(ctx, KindManagement, s.managementTokenFile, s.legacyManagementTokenFile)
	if err != nil {
		return Creds{}, err
	}
	if creds.Management == "" {
		creds.Management = management
	}

	apiKey, err := s.load(ctx, KindAPIKey, s.apiKeyFile, s.legacyAPIKeyFile)
	if err != nil {
		return Creds{}, err
	}
	if creds.APIKey == "" {
		creds.APIKey = apiKey
	}

	return creds, nil
}

// load reads a slot from the current keyring, then the current file, then the
// previous keyring, then the previous file. The current location always wins;
// the previous one only keeps an existing setup working.
func (s *Store) load(ctx context.Context, kind Kind, path, legacyPath string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	if v := s.fromKeyring(ServiceName, kind); v != "" {
		return v, nil
	}

	v, err := readSecretFile(path)
	if err != nil || v != "" {
		return v, err
	}

	if v := s.fromKeyring(ServiceNameLegacy, kind); v != "" {
		return v, nil
	}

	return readSecretFile(legacyPath)
}

// fromKeyring returns the trimmed secret stored under service, or "" when the
// keyring is disabled, unreachable, or holds nothing.
func (s *Store) fromKeyring(service string, kind Kind) string {
	if !s.keyringEnabled {
		return ""
	}
	v, err := s.keyring.Get(service, string(kind))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(v)
}

// readSecretFile enforces 0600 (no group or world access) before reading.
func readSecretFile(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", fmt.Errorf("credentials: inspect %s: %w", path, err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("credentials: %s is a directory", path)
	}
	// Windows reports 0666 for every file, so the group/world check would reject
	// the fallback unconditionally. There the file's protection comes from the
	// directory ACL that writeSecretFile sets to 0700.
	if PermissionsAreEnforced {
		if perm := info.Mode().Perm(); perm&0o077 != 0 {
			return "", ErrInsecurePermissions
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("credentials: read %s: %w", path, err)
	}
	return strings.TrimSpace(string(data)), nil
}
