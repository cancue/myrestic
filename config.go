package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Config holds all myrestic configuration.
type Config struct {
	ActiveRepo string            `toml:"active_repo"`
	Repos      map[string]string `toml:"repos"`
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
func (fs *FileStore) Load() (*Config, error) {
	cfg := &Config{Repos: make(map[string]string)}
	path := filepath.Join(fs.dir, "config.toml")

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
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

	return cfg, nil
}

// Save writes the config to disk atomically (temp file + rename).
func (fs *FileStore) Save(cfg *Config) error {
	if err := os.MkdirAll(fs.dir, 0700); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	tmp, err := os.CreateTemp(fs.dir, ".config-*.tmp")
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

	configPath := filepath.Join(fs.dir, "config.toml")
	if err := os.Rename(tmpPath, configPath); err != nil {
		return fmt.Errorf("committing config: %w", err)
	}

	return nil
}

// DefaultConfigDir returns ~/.myrestic, creating it if needed.
func DefaultConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("determining home directory: %w", err)
	}

	dir := filepath.Join(home, ".myrestic")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", fmt.Errorf("creating config directory: %w", err)
	}

	return dir, nil
}
