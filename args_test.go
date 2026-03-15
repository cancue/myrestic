package main

import (
	"reflect"
	"testing"
)

func TestParseArgs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		args       []string
		wantRepo   string
		wantSubcmd string
		wantRestic []string
	}{
		{
			name:       "no flags",
			args:       []string{"backup", "/data"},
			wantSubcmd: "backup",
			wantRestic: []string{"backup", "/data"},
		},
		{
			name:       "r flag before subcommand",
			args:       []string{"-r", "home", "backup", "/data"},
			wantRepo:   "home",
			wantSubcmd: "backup",
			wantRestic: []string{"backup", "/data"},
		},
		{
			name:       "r flag after subcommand",
			args:       []string{"backup", "-r", "home", "/data"},
			wantRepo:   "home",
			wantSubcmd: "backup",
			wantRestic: []string{"backup", "/data"},
		},
		{
			name:       "repo long flag",
			args:       []string{"--repo", "work", "snapshots"},
			wantRepo:   "work",
			wantSubcmd: "snapshots",
			wantRestic: []string{"snapshots"},
		},
		{
			name:       "r flag with equals",
			args:       []string{"-r=home", "backup"},
			wantRepo:   "home",
			wantSubcmd: "backup",
			wantRestic: []string{"backup"},
		},
		{
			name:       "repo long flag with equals",
			args:       []string{"--repo=work", "snapshots"},
			wantRepo:   "work",
			wantSubcmd: "snapshots",
			wantRestic: []string{"snapshots"},
		},
		{
			name:       "after double dash not treated as flag",
			args:       []string{"backup", "--", "-r", "notflag"},
			wantSubcmd: "backup",
			wantRestic: []string{"backup", "--", "-r", "notflag"},
		},
		{
			name:       "no args",
			args:       []string{},
			wantRestic: nil,
		},
		{
			name:       "only subcommand",
			args:       []string{"snapshots"},
			wantSubcmd: "snapshots",
			wantRestic: []string{"snapshots"},
		},
		{
			name:       "preserves other flags",
			args:       []string{"-r", "home", "backup", "--tag", "daily", "--exclude", "/tmp"},
			wantRepo:   "home",
			wantSubcmd: "backup",
			wantRestic: []string{"backup", "--tag", "daily", "--exclude", "/tmp"},
		},
		{
			name:       "r flag at end without value",
			args:       []string{"backup", "-r"},
			wantSubcmd: "backup",
			wantRestic: []string{"backup", "-r"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := ParseArgs(tt.args)

			if got.RepoFlag != tt.wantRepo {
				t.Errorf("RepoFlag = %q, want %q", got.RepoFlag, tt.wantRepo)
			}
			if got.Subcommand != tt.wantSubcmd {
				t.Errorf("Subcommand = %q, want %q", got.Subcommand, tt.wantSubcmd)
			}
			if !reflect.DeepEqual(got.ResticArgs, tt.wantRestic) {
				t.Errorf("ResticArgs = %v, want %v", got.ResticArgs, tt.wantRestic)
			}
		})
	}
}
