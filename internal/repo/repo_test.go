package repo

import (
	"bytes"
	"os"
	"path/filepath"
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
	return &memStore{cfg: &config.Config{
		Repos:    make(map[string]string),
		Mappings: make(map[string]string),
	}}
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

	if store.cfg.Repos["home"] != "/Volumes/Backup/home" {
		t.Errorf("Repos[home] = %q, want %q", store.cfg.Repos["home"], "/Volumes/Backup/home")
	}
}

func TestSet_UpdateExisting(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	store.cfg.Repos["home"] = "/old/path"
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

func TestList_Sorted(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	store.cfg.Repos["home"] = "/a"
	store.cfg.Repos["work"] = "/b"
	var buf bytes.Buffer

	if err := List(store, &buf); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	homeIdx := strings.Index(output, "home")
	workIdx := strings.Index(output, "work")
	if homeIdx < 0 || workIdx < 0 {
		t.Fatalf("missing entries in output: %q", output)
	}
	if homeIdx > workIdx {
		t.Errorf("repos not sorted: home at %d, work at %d", homeIdx, workIdx)
	}
}

func TestRemap_NewMapping(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	store.cfg.Repos["home"] = "/vol/home"
	var buf bytes.Buffer

	if err := Remap(store, "/src/a", "home", &buf); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if store.cfg.Mappings["/src/a"] != "home" {
		t.Errorf("Mappings[/src/a] = %q, want home", store.cfg.Mappings["/src/a"])
	}
	if !strings.Contains(buf.String(), "mapped to home") {
		t.Errorf("output = %q", buf.String())
	}
}

func TestRemap_OverwriteExisting(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	store.cfg.Repos["home"] = "/vol/home"
	store.cfg.Repos["work"] = "/vol/work"
	store.cfg.Mappings["/src/a"] = "home"
	var buf bytes.Buffer

	if err := Remap(store, "/src/a", "work", &buf); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if store.cfg.Mappings["/src/a"] != "work" {
		t.Errorf("Mappings[/src/a] = %q, want work", store.cfg.Mappings["/src/a"])
	}
	if !strings.Contains(buf.String(), "home → work") {
		t.Errorf("output = %q, want 'home → work'", buf.String())
	}
}

func TestRemap_UnknownRepo(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	var buf bytes.Buffer

	err := Remap(store, "/src/a", "nope", &buf)
	if err == nil {
		t.Fatal("expected error for unknown repo, got nil")
	}
}

func TestRemap_NormalizesSource(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	store.cfg.Repos["home"] = "/vol/home"
	var buf bytes.Buffer

	if err := Remap(store, "/src/a/../a/", "home", &buf); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, ok := store.cfg.Mappings["/src/a"]; !ok {
		t.Errorf("expected normalized key /src/a, got %v", store.cfg.Mappings)
	}
}

func TestRemap_RelativeSourceResolvesToCwd(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	store.cfg.Repos["home"] = "/vol/home"
	var buf bytes.Buffer

	if err := Remap(store, "rel/sub", "home", &buf); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	want := filepath.Join(cwd, "rel/sub")
	if _, ok := store.cfg.Mappings[want]; !ok {
		t.Errorf("expected key %q, got %v", want, store.cfg.Mappings)
	}
}

func TestListMappings_Empty(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	var buf bytes.Buffer

	if err := ListMappings(store, &buf); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), "no source mappings") {
		t.Errorf("output = %q", buf.String())
	}
}

func TestListMappings_Sorted(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	store.cfg.Mappings["/src/b"] = "work"
	store.cfg.Mappings["/src/a"] = "home"
	var buf bytes.Buffer

	if err := ListMappings(store, &buf); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	aIdx := strings.Index(output, "/src/a")
	bIdx := strings.Index(output, "/src/b")
	if aIdx < 0 || bIdx < 0 {
		t.Fatalf("missing entries: %q", output)
	}
	if aIdx > bIdx {
		t.Errorf("mappings not sorted: /src/a at %d, /src/b at %d", aIdx, bIdx)
	}
}
