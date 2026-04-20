package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Config holds all myrestic configuration.
//
// Repos maps a user-facing alias to an absolute repository path.
// Mappings records which repo (by name) a given source path was last backed up to,
// keyed by the absolute, cleaned source path.
type Config struct {
	Repos    map[string]string `toml:"repos"`
	Mappings map[string]string `toml:"mappings"`
}

// Store defines the interface for loading and saving config.
type Store interface {
	Load() (*Config, error)
	Save(*Config) error
}

// FileStore implements Store using a TOML file on disk.
type FileStore struct {
	dir string
}

// NewFileStore creates a FileStore for the given config directory.
func NewFileStore(dir string) *FileStore {
	return &FileStore{dir: dir}
}

// Load reads the config from disk. Returns an empty Config if the file does not exist.
func (s *FileStore) Load() (*Config, error) {
	cfg := newEmptyConfig()
	path := filepath.Join(s.dir, "config.toml")

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	if err := toml.Unmarshal(data, cfg); err != nil {
		backupPath := path + ".corrupt"
		_ = os.Rename(path, backupPath)
		return nil, fmt.Errorf("config is corrupt (backed up to %s): %w", backupPath, err)
	}

	if cfg.Repos == nil {
		cfg.Repos = make(map[string]string)
	}
	if cfg.Mappings == nil {
		cfg.Mappings = make(map[string]string)
	}

	return cfg, nil
}

// Save writes the config to disk atomically (temp file + rename).
func (s *FileStore) Save(cfg *Config) error {
	if err := os.MkdirAll(s.dir, 0700); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	tmp, err := os.CreateTemp(s.dir, ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("creating temp file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	encoder := toml.NewEncoder(tmp)
	if err := encoder.Encode(cfg); err != nil {
		tmp.Close()
		return fmt.Errorf("encoding config: %w", err)
	}

	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("syncing config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("closing temp file: %w", err)
	}

	configPath := filepath.Join(s.dir, "config.toml")
	if err := os.Rename(tmpPath, configPath); err != nil {
		return fmt.Errorf("committing config: %w", err)
	}

	return nil
}

// DefaultConfigDir returns ~/.myrestic. Directory creation is handled by FileStore.Save.
func DefaultConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("determining home directory: %w", err)
	}

	return filepath.Join(home, ".myrestic"), nil
}

func newEmptyConfig() *Config {
	return &Config{
		Repos:    make(map[string]string),
		Mappings: make(map[string]string),
	}
}
