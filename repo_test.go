package main

import (
	"testing"
)

// memStore is an in-memory Store implementation for testing.
type memStore struct {
	cfg     *Config
	saveErr error
}

func newMemStore() *memStore {
	return &memStore{cfg: &Config{Repos: make(map[string]string)}}
}

func (m *memStore) Load() (*Config, error) { return m.cfg, nil }
func (m *memStore) Save(cfg *Config) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.cfg = cfg
	return nil
}

func TestRunRepoSet_NewRepo(t *testing.T) {
	t.Parallel()
	store := newMemStore()

	if err := RunRepoSet(store, "home", "/Volumes/Backup/home"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if store.cfg.ActiveRepo != "home" {
		t.Errorf("ActiveRepo = %q, want %q", store.cfg.ActiveRepo, "home")
	}
	if store.cfg.Repos["home"] != "/Volumes/Backup/home" {
		t.Errorf("Repos[home] = %q, want %q", store.cfg.Repos["home"], "/Volumes/Backup/home")
	}
}

func TestRunRepoSet_UpdateExisting(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	store.cfg.Repos["home"] = "/old/path"
	store.cfg.ActiveRepo = "home"

	if err := RunRepoSet(store, "home", "/new/path"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if store.cfg.Repos["home"] != "/new/path" {
		t.Errorf("Repos[home] = %q, want %q", store.cfg.Repos["home"], "/new/path")
	}
}

func TestRunRepoSet_RelativePath(t *testing.T) {
	t.Parallel()
	store := newMemStore()

	err := RunRepoSet(store, "home", "relative/path")
	if err == nil {
		t.Fatal("expected error for relative path, got nil")
	}
}

func TestRunRepoSet_CleansPath(t *testing.T) {
	t.Parallel()
	store := newMemStore()

	if err := RunRepoSet(store, "home", "/repo/a/../b/"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if store.cfg.Repos["home"] != "/repo/b" {
		t.Errorf("Repos[home] = %q, want %q", store.cfg.Repos["home"], "/repo/b")
	}
}

func TestRunRepoList_Empty(t *testing.T) {
	t.Parallel()
	store := newMemStore()

	if err := RunRepoList(store); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunRepoList_WithRepos(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	store.cfg.ActiveRepo = "home"
	store.cfg.Repos["home"] = "/a"
	store.cfg.Repos["work"] = "/b"

	if err := RunRepoList(store); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
