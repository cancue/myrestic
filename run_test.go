package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBuildResticArgs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		repoPath string
		args     []string
		want     []string
	}{
		{
			name:     "with repo path",
			repoPath: "/repo/backup",
			args:     []string{"backup", "/data"},
			want:     []string{"restic", "-r", "/repo/backup", "backup", "/data"},
		},
		{
			name:     "empty repo path",
			repoPath: "",
			args:     []string{"version"},
			want:     []string{"restic", "version"},
		},
		{
			name:     "with flags",
			repoPath: "/repo",
			args:     []string{"snapshots", "--json"},
			want:     []string{"restic", "-r", "/repo", "snapshots", "--json"},
		},
		{
			name:     "no args",
			repoPath: "/repo",
			args:     nil,
			want:     []string{"restic", "-r", "/repo"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := BuildResticArgs(tt.repoPath, tt.args)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFindRestic_EnvOverride(t *testing.T) {
	// Cannot use t.Parallel with t.Setenv
	dir := t.TempDir()
	fakeBin := filepath.Join(dir, "restic")
	if err := os.WriteFile(fakeBin, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("creating fake binary: %v", err)
	}

	t.Setenv("MYRESTIC_RESTIC_BINARY", fakeBin)

	path, err := FindRestic()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path != fakeBin {
		t.Errorf("got %q, want %q", path, fakeBin)
	}
}

func TestFindRestic_EnvOverrideNotFound(t *testing.T) {
	t.Setenv("MYRESTIC_RESTIC_BINARY", "/nonexistent/restic")

	_, err := FindRestic()
	if err == nil {
		t.Fatal("expected error for nonexistent binary, got nil")
	}
}
