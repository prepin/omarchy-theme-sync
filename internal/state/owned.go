package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const OwnedFileName = "owned.json"

type OwnedManifest struct {
	Files map[string][]string `json:"files"`
}

type OwnedStore struct {
	filePath string
}

func NewOwnedStore(paths Paths) *OwnedStore {
	return &OwnedStore{filePath: filepath.Join(paths.StateDir, OwnedFileName)}
}

func (s *OwnedStore) Load() (OwnedManifest, error) {
	owned := OwnedManifest{Files: map[string][]string{}}

	raw, err := os.ReadFile(s.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return owned, nil
		}

		return OwnedManifest{}, fmt.Errorf("read owned manifest: %w", err)
	}

	if err := json.Unmarshal(raw, &owned); err != nil {
		return OwnedManifest{}, fmt.Errorf("unmarshal owned manifest: %w", err)
	}

	if owned.Files == nil {
		owned.Files = map[string][]string{}
	}

	return owned, nil
}

func (s *OwnedStore) Save(owned OwnedManifest) error {
	if owned.Files == nil {
		owned.Files = map[string][]string{}
	}

	if err := EnsureDir(filepath.Dir(s.filePath)); err != nil {
		return err
	}

	raw, err := json.MarshalIndent(owned, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal owned manifest: %w", err)
	}

	if err := os.WriteFile(s.filePath, raw, 0o644); err != nil {
		return fmt.Errorf("write owned manifest: %w", err)
	}

	return nil
}
