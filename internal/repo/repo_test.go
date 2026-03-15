package repo

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cancue/myrestic/internal/config"
)

// memStore is an in-memory Store implementation for testing.
type memStore struct {
	cfg     *config.Config
	saveErr error
}

func newMemStore() *memStore {
	return &memStore{cfg: &config.Config{Repos: make(map[string]string)}}
}

func (m *memStore) Load() (*config.Config, error) { return m.cfg, nil }
func (m *memStore) Save(cfg *config.Config) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.cfg = cfg
	return nil
}

func TestSet_NewRepo(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	var buf bytes.Buffer

	if err := Set(store, "home", "/Volumes/Backup/home", &buf); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if store.cfg.ActiveRepo != "home" {
		t.Errorf("ActiveRepo = %q, want %q", store.cfg.ActiveRepo, "home")
	}
	if store.cfg.Repos["home"] != "/Volumes/Backup/home" {
		t.Errorf("Repos[home] = %q, want %q", store.cfg.Repos["home"], "/Volumes/Backup/home")
	}
	if !strings.Contains(buf.String(), "now active") {
		t.Errorf("output = %q, want to contain 'now active'", buf.String())
	}
}

func TestSet_UpdateExisting(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	store.cfg.Repos["home"] = "/old/path"
	store.cfg.ActiveRepo = "home"
	var buf bytes.Buffer

	if err := Set(store, "home", "/new/path", &buf); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if store.cfg.Repos["home"] != "/new/path" {
		t.Errorf("Repos[home] = %q, want %q", store.cfg.Repos["home"], "/new/path")
	}
}

func TestSet_RelativePath(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	var buf bytes.Buffer

	err := Set(store, "home", "relative/path", &buf)
	if err == nil {
		t.Fatal("expected error for relative path, got nil")
	}
}

func TestSet_CleansPath(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	var buf bytes.Buffer

	if err := Set(store, "home", "/repo/a/../b/", &buf); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if store.cfg.Repos["home"] != "/repo/b" {
		t.Errorf("Repos[home] = %q, want %q", store.cfg.Repos["home"], "/repo/b")
	}
}

func TestList_Empty(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	var buf bytes.Buffer

	if err := List(store, &buf); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(buf.String(), "no repositories configured") {
		t.Errorf("output = %q, want 'no repositories configured'", buf.String())
	}
}

func TestList_WithRepos(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	store.cfg.ActiveRepo = "home"
	store.cfg.Repos["home"] = "/a"
	store.cfg.Repos["work"] = "/b"
	var buf bytes.Buffer

	if err := List(store, &buf); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "* home") {
		t.Errorf("output missing active marker for home: %q", output)
	}
	if !strings.Contains(output, "  work") {
		t.Errorf("output missing work entry: %q", output)
	}

	// Verify sorted order: home should appear before work
	homeIdx := strings.Index(output, "home")
	workIdx := strings.Index(output, "work")
	if homeIdx > workIdx {
		t.Errorf("repos not sorted: home at %d, work at %d", homeIdx, workIdx)
	}
}
