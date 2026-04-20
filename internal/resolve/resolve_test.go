package resolve

import (
	"errors"
	"strings"
	"testing"

	"github.com/cancue/myrestic/internal/config"
)

func TestRepoRef(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		rFlag    string
		cfg      *config.Config
		wantName string
		wantPath string
		wantErr  error
	}{
		{
			name:     "known alias",
			rFlag:    "home",
			cfg:      &config.Config{Repos: map[string]string{"home": "/vol/home"}},
			wantName: "home",
			wantPath: "/vol/home",
		},
		{
			name:     "absolute path passthrough",
			rFlag:    "/vol/other",
			cfg:      &config.Config{Repos: map[string]string{}},
			wantName: "",
			wantPath: "/vol/other",
		},
		{
			name:     "absolute path matches existing",
			rFlag:    "/vol/home",
			cfg:      &config.Config{Repos: map[string]string{"home": "/vol/home"}},
			wantName: "home",
			wantPath: "/vol/home",
		},
		{
			name:    "empty flag",
			rFlag:   "",
			cfg:     &config.Config{Repos: map[string]string{}},
			wantErr: ErrRepoFlagRequired,
		},
		{
			name:    "unknown non-absolute",
			rFlag:   "nope",
			cfg:     &config.Config{Repos: map[string]string{}},
			wantErr: &UnknownRepoError{Ref: "nope"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			name, path, err := RepoRef(tt.rFlag, tt.cfg)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				var unk *UnknownRepoError
				if errors.As(tt.wantErr, &unk) {
					var gotUnk *UnknownRepoError
					if !errors.As(err, &gotUnk) {
						t.Fatalf("expected *UnknownRepoError, got %T: %v", err, err)
					}
				} else if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error = %v, want %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if name != tt.wantName {
				t.Errorf("name = %q, want %q", name, tt.wantName)
			}
			if path != tt.wantPath {
				t.Errorf("path = %q, want %q", path, tt.wantPath)
			}
		})
	}
}

func TestBackupRepo_NoFlag_UsesMapping(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{
		Repos:    map[string]string{"home": "/vol/home"},
		Mappings: map[string]string{"/src/a": "home"},
	}

	res, err := BackupRepo("", []string{"/src/a"}, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.RepoName != "home" || res.RepoPath != "/vol/home" {
		t.Errorf("got (%q, %q), want (home, /vol/home)", res.RepoName, res.RepoPath)
	}
	if len(res.NewMappings) != 0 {
		t.Errorf("expected no new mappings, got %v", res.NewMappings)
	}
	if res.NewRepo {
		t.Error("expected NewRepo=false")
	}
}

func TestBackupRepo_NoFlag_UnmappedSource(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{
		Repos:    map[string]string{"home": "/vol/home"},
		Mappings: map[string]string{},
	}

	_, err := BackupRepo("", []string{"/src/new"}, cfg)
	var unmapped *UnmappedSourceError
	if !errors.As(err, &unmapped) {
		t.Fatalf("expected *UnmappedSourceError, got %T: %v", err, err)
	}
	if unmapped.Source != "/src/new" {
		t.Errorf("Source = %q, want /src/new", unmapped.Source)
	}
}

func TestBackupRepo_NoFlag_NoSources(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{Repos: map[string]string{}, Mappings: map[string]string{}}

	_, err := BackupRepo("", nil, cfg)
	if !errors.Is(err, ErrRepoFlagRequired) {
		t.Fatalf("expected ErrRepoFlagRequired, got %v", err)
	}
}

func TestBackupRepo_NoFlag_InconsistentMappings(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{
		Repos: map[string]string{"home": "/vol/home", "work": "/vol/work"},
		Mappings: map[string]string{
			"/src/a": "home",
			"/src/b": "work",
		},
	}

	_, err := BackupRepo("", []string{"/src/a", "/src/b"}, cfg)
	var mm *MismatchError
	if !errors.As(err, &mm) {
		t.Fatalf("expected *MismatchError, got %T: %v", err, err)
	}
	if mm.Source != "" {
		t.Errorf("expected empty Source for cross-source mismatch, got %q", mm.Source)
	}
}

func TestBackupRepo_WithFlag_KnownName_NewSource(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{
		Repos:    map[string]string{"home": "/vol/home"},
		Mappings: map[string]string{},
	}

	res, err := BackupRepo("home", []string{"/src/new"}, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.RepoName != "home" || res.RepoPath != "/vol/home" {
		t.Errorf("got (%q, %q), want (home, /vol/home)", res.RepoName, res.RepoPath)
	}
	if res.NewMappings["/src/new"] != "home" {
		t.Errorf("expected new mapping /src/new → home, got %v", res.NewMappings)
	}
	if res.NewRepo {
		t.Error("expected NewRepo=false for known alias")
	}
}

func TestBackupRepo_WithFlag_AbsolutePath_NewRepo(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{
		Repos:    map[string]string{},
		Mappings: map[string]string{},
	}

	res, err := BackupRepo("/vol/new-repo", []string{"/src/x"}, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.NewRepo {
		t.Error("expected NewRepo=true")
	}
	if res.RepoPath != "/vol/new-repo" {
		t.Errorf("RepoPath = %q, want /vol/new-repo", res.RepoPath)
	}
	if res.RepoName != "new-repo" {
		t.Errorf("RepoName = %q, want new-repo", res.RepoName)
	}
	if res.NewMappings["/src/x"] != "new-repo" {
		t.Errorf("expected mapping /src/x → new-repo, got %v", res.NewMappings)
	}
}

func TestBackupRepo_WithFlag_AbsolutePath_DedupByPath(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{
		Repos:    map[string]string{"home": "/vol/home"},
		Mappings: map[string]string{},
	}

	res, err := BackupRepo("/vol/home", []string{"/src/x"}, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NewRepo {
		t.Error("expected NewRepo=false — path already known")
	}
	if res.RepoName != "home" {
		t.Errorf("RepoName = %q, want home (existing alias for path)", res.RepoName)
	}
}

func TestBackupRepo_WithFlag_ConflictingMapping(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{
		Repos:    map[string]string{"home": "/vol/home", "work": "/vol/work"},
		Mappings: map[string]string{"/src/a": "home"},
	}

	_, err := BackupRepo("work", []string{"/src/a"}, cfg)
	var mm *MismatchError
	if !errors.As(err, &mm) {
		t.Fatalf("expected *MismatchError, got %T: %v", err, err)
	}
	if mm.Source != "/src/a" {
		t.Errorf("Source = %q, want /src/a", mm.Source)
	}
	if !strings.Contains(mm.Error(), "repo remap") {
		t.Errorf("error should mention 'repo remap': %v", mm)
	}
}

func TestBackupRepo_WithFlag_UnknownName(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{
		Repos:    map[string]string{},
		Mappings: map[string]string{},
	}

	_, err := BackupRepo("nope", []string{"/src/a"}, cfg)
	var unk *UnknownRepoError
	if !errors.As(err, &unk) {
		t.Fatalf("expected *UnknownRepoError, got %T: %v", err, err)
	}
}

func TestBackupRepo_WithFlag_AutoNamesCollide(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{
		Repos:    map[string]string{"backup": "/vol/a/backup"},
		Mappings: map[string]string{},
	}

	res, err := BackupRepo("/vol/b/backup", []string{"/src/x"}, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.RepoName != "backup-2" {
		t.Errorf("RepoName = %q, want backup-2", res.RepoName)
	}
}
