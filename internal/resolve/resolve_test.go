package resolve

import (
	"errors"
	"strings"
	"testing"

	"github.com/cancue/myrestic/internal/config"
)

func TestRepo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		rFlag      string
		cfg        *config.Config
		want       string
		wantErr    bool
		wantErrMsg string
	}{
		{
			name:  "no flag uses active repo",
			rFlag: "",
			cfg: &config.Config{
				ActiveRepo: "home",
				Repos:      map[string]string{"home": "/Volumes/Backup/home"},
			},
			want: "/Volumes/Backup/home",
		},
		{
			name:    "no flag no active repo",
			rFlag:   "",
			cfg:     &config.Config{Repos: map[string]string{}},
			wantErr: true,
		},
		{
			name:  "no flag active repo not in repos map",
			rFlag: "",
			cfg: &config.Config{
				ActiveRepo: "deleted",
				Repos:      map[string]string{},
			},
			wantErr:    true,
			wantErrMsg: "active repo",
		},
		{
			name:  "name lookup",
			rFlag: "work",
			cfg: &config.Config{
				Repos: map[string]string{"work": "/Volumes/Backup/work"},
			},
			want: "/Volumes/Backup/work",
		},
		{
			name:  "path passthrough",
			rFlag: "/abs/path/to/repo",
			cfg:   &config.Config{Repos: map[string]string{}},
			want:  "/abs/path/to/repo",
		},
		{
			name:  "unknown name passes through",
			rFlag: "nonexistent",
			cfg:   &config.Config{Repos: map[string]string{"home": "/a"}},
			want:  "nonexistent",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := Repo(tt.rFlag, tt.cfg)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if tt.wantErrMsg != "" && !strings.Contains(err.Error(), tt.wantErrMsg) {
					t.Fatalf("error %q does not contain %q", err.Error(), tt.wantErrMsg)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCheckMismatch(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		activeRepo   string
		resolvedPath string
		wantErr      bool
	}{
		{"empty saved no guard", "", "/any/path", false},
		{"same path safe", "/repo/a", "/repo/a", false},
		{"different path mismatch", "/repo/a", "/repo/b", true},
		{"trailing slash normalized", "/repo/a/", "/repo/a", false},
		{"double slash normalized", "/repo//a", "/repo/a", false},
		{"dot component normalized", "/repo/./a", "/repo/a", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := CheckMismatch(tt.activeRepo, tt.resolvedPath)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected MismatchError, got nil")
				}
				var me *MismatchError
				if !errors.As(err, &me) {
					t.Fatalf("expected *MismatchError, got %T", err)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			}
		})
	}
}
