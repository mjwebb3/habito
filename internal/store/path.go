package store

import (
	"os"
	"path/filepath"
)

// DefaultPath returns the path to the habito store, honoring HABITO_HOME
// for tests and unusual setups.
func DefaultPath() (string, error) {
	if env := os.Getenv("HABITO_HOME"); env != "" {
		return filepath.Join(env, "store.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".habito", "store.json"), nil
}
