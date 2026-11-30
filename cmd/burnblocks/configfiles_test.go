package main

import (
	"os"
	"path/filepath"
	"testing"
)

// configFilesFor must prefer the current configuration file, fall back to the
// previous one only when the current is absent, and always honour an explicit
// path. Merging both would let a superseded setting silently override the file
// that replaced it.
func TestConfigFilesForSelectsOneFile(t *testing.T) {
	dir := t.TempDir()
	current := filepath.Join(dir, "burnblocks", "config.yaml")
	legacy := filepath.Join(dir, "kimiburn", "config.yaml")

	// Neither exists: the current path is returned so defaults still load.
	if got := configFilesFor(current, legacy, ""); len(got) != 1 || got[0] != current {
		t.Errorf("files = %v, want [%s]", got, current)
	}

	// Only the previous file exists: it is used as a fallback.
	if err := os.MkdirAll(filepath.Dir(legacy), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("version: 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := configFilesFor(current, legacy, ""); len(got) != 1 || got[0] != legacy {
		t.Errorf("files = %v, want [%s]", got, legacy)
	}

	// Both exist: the current file wins and the previous file is not merged.
	if err := os.MkdirAll(filepath.Dir(current), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(current, []byte("version: 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := configFilesFor(current, legacy, ""); len(got) != 1 || got[0] != current {
		t.Errorf("files = %v, want [%s]", got, current)
	}

	// An explicit path always wins.
	explicit := filepath.Join(dir, "explicit.yaml")
	if got := configFilesFor(current, legacy, explicit); len(got) != 1 || got[0] != explicit {
		t.Errorf("files = %v, want [%s]", got, explicit)
	}
}
