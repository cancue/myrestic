package restic

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBuildArgs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		binary   string
		repoPath string
		args     []string
		want     []string
	}{
		{
			name:     "with repo path",
			binary:   "/usr/bin/restic",
			repoPath: "/repo/backup",
			args:     []string{"backup", "/data"},
			want:     []string{"/usr/bin/restic", "-r", "/repo/backup", "backup", "/data"},
		},
		{
			name:     "empty repo path",
			binary:   "/usr/bin/restic",
			repoPath: "",
			args:     []string{"version"},
			want:     []string{"/usr/bin/restic", "version"},
		},
		{
			name:     "with flags",
			binary:   "/usr/bin/restic",
			repoPath: "/repo",
			args:     []string{"snapshots", "--json"},
			want:     []string{"/usr/bin/restic", "-r", "/repo", "snapshots", "--json"},
		},
		{
			name:     "no args",
			binary:   "/opt/homebrew/bin/restic",
			repoPath: "/repo",
			args:     nil,
			want:     []string{"/opt/homebrew/bin/restic", "-r", "/repo"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := BuildArgs(tt.binary, tt.repoPath, tt.args)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFindBinary_EnvOverride(t *testing.T) {
	dir := t.TempDir()
	fakeBin := filepath.Join(dir, "restic")
	if err := os.WriteFile(fakeBin, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("creating fake binary: %v", err)
	}

	t.Setenv("MYRESTIC_RESTIC_BINARY", fakeBin)

	path, err := FindBinary()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path != fakeBin {
		t.Errorf("got %q, want %q", path, fakeBin)
	}
}

func TestFindBinary_EnvOverrideNotFound(t *testing.T) {
	t.Setenv("MYRESTIC_RESTIC_BINARY", "/nonexistent/restic")

	_, err := FindBinary()
	if err == nil {
		t.Fatal("expected error for nonexistent binary, got nil")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
