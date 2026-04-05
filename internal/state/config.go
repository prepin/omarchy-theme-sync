package state

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

const ConfigFileName = "config.toml"

type Config struct {
	Integrations map[string]IntegrationConfig `toml:"integrations"`
}

type IntegrationConfig struct {
	Enabled bool   `toml:"enabled"`
	Mode    string `toml:"mode,omitempty"`
}

type ConfigStore struct {
	filePath string
}

func NewConfigStore(paths Paths) *ConfigStore {
	return &ConfigStore{filePath: filepath.Join(paths.ConfigDir, ConfigFileName)}
}

func (s *ConfigStore) Load() (Config, error) {
	cfg := defaultConfig()

	if _, err := os.Stat(s.filePath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}

		return Config{}, fmt.Errorf("stat config file: %w", err)
	}

	if _, err := toml.DecodeFile(s.filePath, &cfg); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}

	if cfg.Integrations == nil {
		cfg.Integrations = map[string]IntegrationConfig{}
	}

	return cfg, nil
}

func (s *ConfigStore) Save(cfg Config) error {
	if cfg.Integrations == nil {
		cfg.Integrations = map[string]IntegrationConfig{}
	}

	if err := EnsureDir(filepath.Dir(s.filePath)); err != nil {
		return err
	}

	fh, err := os.Create(s.filePath)
	if err != nil {
		return fmt.Errorf("create config file: %w", err)
	}
	defer fh.Close()

	encoder := toml.NewEncoder(fh)
	if err := encoder.Encode(cfg); err != nil {
		return fmt.Errorf("encode config: %w", err)
	}

	return nil
}

func defaultConfig() Config {
	return Config{
		Integrations: map[string]IntegrationConfig{
			"delta": {
				Enabled: false,
			},
			"lazygit": {
				Enabled: false,
				Mode:    "wrapper",
			},
			"zed": {
				Enabled: false,
			},
		},
	}
}
