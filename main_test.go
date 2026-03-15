package main

import (
	"testing"
)

func TestParseRepoSetFlags(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		args     []string
		wantName string
		wantPath string
	}{
		{
			name:     "standard flags",
			args:     []string{"--name", "home", "--path", "/Volumes/Backup"},
			wantName: "home",
			wantPath: "/Volumes/Backup",
		},
		{
			name:     "equals syntax",
			args:     []string{"--name=work", "--path=/mnt/work"},
			wantName: "work",
			wantPath: "/mnt/work",
		},
		{
			name:     "mixed",
			args:     []string{"--name", "home", "--path=/Volumes/Backup"},
			wantName: "home",
			wantPath: "/Volumes/Backup",
		},
		{
			name:     "missing name",
			args:     []string{"--path", "/a"},
			wantPath: "/a",
		},
		{
			name:     "missing path",
			args:     []string{"--name", "home"},
			wantName: "home",
		},
		{
			name: "empty args",
			args: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			name, path := parseRepoSetFlags(tt.args)
			if name != tt.wantName {
				t.Errorf("name = %q, want %q", name, tt.wantName)
			}
			if path != tt.wantPath {
				t.Errorf("path = %q, want %q", path, tt.wantPath)
			}
		})
	}
}

func TestGenerateRepoName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		path     string
		existing map[string]string
		want     string
	}{
		{
			name:     "simple path",
			path:     "/Volumes/Backup/home",
			existing: map[string]string{},
			want:     "home",
		},
		{
			name:     "conflict generates suffix",
			path:     "/Volumes/Backup/home-new",
			existing: map[string]string{"home": "/old"},
			want:     "home-new",
		},
		{
			name:     "exact name conflict",
			path:     "/new/work",
			existing: map[string]string{"work": "/old/work"},
			want:     "work-2",
		},
		{
			name:     "trailing slash",
			path:     "/Volumes/Backup/data/",
			existing: map[string]string{},
			want:     "data",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cfg := &Config{Repos: tt.existing}
			got := generateRepoName(tt.path, cfg)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAutoSaveRepo(t *testing.T) {
	t.Parallel()

	t.Run("new repo is saved", func(t *testing.T) {
		t.Parallel()
		store := newMemStore()
		cfg := store.cfg

		if err := autoSaveRepo(store, cfg, "/Volumes/Backup/home"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if store.cfg.ActiveRepo == "" {
			t.Error("ActiveRepo should be set")
		}
		if store.cfg.Repos[store.cfg.ActiveRepo] != "/Volumes/Backup/home" {
			t.Errorf("repo path = %q, want %q", store.cfg.Repos[store.cfg.ActiveRepo], "/Volumes/Backup/home")
		}
	})

	t.Run("existing repo becomes active", func(t *testing.T) {
		t.Parallel()
		store := newMemStore()
		store.cfg.Repos["home"] = "/Volumes/Backup/home"
		store.cfg.ActiveRepo = "work"

		if err := autoSaveRepo(store, store.cfg, "/Volumes/Backup/home"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if store.cfg.ActiveRepo != "home" {
			t.Errorf("ActiveRepo = %q, want %q", store.cfg.ActiveRepo, "home")
		}
	})

	t.Run("already active repo is no-op", func(t *testing.T) {
		t.Parallel()
		store := newMemStore()
		store.cfg.Repos["home"] = "/Volumes/Backup/home"
		store.cfg.ActiveRepo = "home"

		if err := autoSaveRepo(store, store.cfg, "/Volumes/Backup/home"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestDropFirst(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		args   []string
		target string
		want   []string
	}{
		{"removes target", []string{"repo", "set", "--name", "a"}, "repo", []string{"set", "--name", "a"}},
		{"target not found", []string{"set", "--name", "a"}, "repo", []string{"set", "--name", "a"}},
		{"empty args", []string{}, "repo", []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// Make a copy to avoid mutation issues
			input := make([]string, len(tt.args))
			copy(input, tt.args)
			got := dropFirst(input, tt.target)
			if len(got) != len(tt.want) {
				t.Fatalf("len = %d, want %d: got %v", len(got), len(tt.want), got)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("got[%d] = %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}
