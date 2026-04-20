package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileStore_LoadEmpty(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	store := NewFileStore(dir)

	cfg, err := store.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Repos) != 0 {
		t.Errorf("expected empty Repos, got %v", cfg.Repos)
	}
	if len(cfg.Mappings) != 0 {
		t.Errorf("expected empty Mappings, got %v", cfg.Mappings)
	}
}

func TestFileStore_RoundTrip(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	store := NewFileStore(dir)

	original := &Config{
		Repos: map[string]string{
			"home": "/Volumes/Backup/home",
			"work": "/Volumes/Backup/work",
		},
		Mappings: map[string]string{
			"/Users/alice/docs": "home",
			"/Users/alice/code": "work",
		},
	}

	if err := store.Save(original); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if len(loaded.Repos) != len(original.Repos) {
		t.Fatalf("Repos count = %d, want %d", len(loaded.Repos), len(original.Repos))
	}
	for k, v := range original.Repos {
		if loaded.Repos[k] != v {
			t.Errorf("Repos[%q] = %q, want %q", k, loaded.Repos[k], v)
		}
	}
	if len(loaded.Mappings) != len(original.Mappings) {
		t.Fatalf("Mappings count = %d, want %d", len(loaded.Mappings), len(original.Mappings))
	}
	for k, v := range original.Mappings {
		if loaded.Mappings[k] != v {
			t.Errorf("Mappings[%q] = %q, want %q", k, loaded.Mappings[k], v)
		}
	}
}

func TestFileStore_LoadCorrupt(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	store := NewFileStore(dir)

	configPath := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(configPath, []byte("{{invalid toml"), 0600); err != nil {
		t.Fatalf("writing corrupt file: %v", err)
	}

	_, err := store.Load()
	if err == nil {
		t.Fatal("expected error for corrupt config, got nil")
	}

	corruptPath := configPath + ".corrupt"
	if _, statErr := os.Stat(corruptPath); os.IsNotExist(statErr) {
		t.Error("corrupt backup file was not created")
	}
}

func TestFileStore_AtomicWrite(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	store := NewFileStore(dir)

	cfg := &Config{Repos: map[string]string{"test": "/tmp/test"}}
	if err := store.Save(cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading dir: %v", err)
	}

	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".tmp" {
			t.Errorf("temp file %q was not cleaned up", e.Name())
		}
	}
}

func TestFileStore_SaveCreatesDir(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "nonexistent", "subdir")
	store := NewFileStore(dir)

	cfg := &Config{Repos: map[string]string{"a": "/a"}}
	if err := store.Save(cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if !info.IsDir() {
		t.Error("expected directory")
	}
}
