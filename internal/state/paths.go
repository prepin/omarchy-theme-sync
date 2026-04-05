package state

import (
	"fmt"
	"os"
	"path/filepath"
)

type Paths struct {
	ConfigDir string
	StateDir  string
}

func DefaultPaths() (Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, fmt.Errorf("resolve home directory: %w", err)
	}

	return Paths{
		ConfigDir: filepath.Join(home, ".config", "omarchy-theme-sync"),
		StateDir:  filepath.Join(home, ".local", "state", "omarchy-theme-sync"),
	}, nil
}

func EnsureDir(path string) error {
	if err := os.MkdirAll(path, 0o755); err != nil {
		return fmt.Errorf("create directory %s: %w", path, err)
	}

	return nil
}
