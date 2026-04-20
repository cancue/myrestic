package source

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestNormalize(t *testing.T) {
	t.Parallel()

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}

	tests := []struct {
		name string
		in   string
		want string
	}{
		{"absolute clean", "/a/b", "/a/b"},
		{"trailing slash", "/a/b/", "/a/b"},
		{"dot component", "/a/./b", "/a/b"},
		{"parent component", "/a/c/../b", "/a/b"},
		{"relative", "sub/dir", filepath.Join(cwd, "sub/dir")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := Normalize(tt.in)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Normalize(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestExtract(t *testing.T) {
	t.Parallel()

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}

	tests := []struct {
		name string
		args []string
		want []string
	}{
		{
			name: "not a backup command",
			args: []string{"snapshots"},
			want: nil,
		},
		{
			name: "empty args",
			args: []string{},
			want: nil,
		},
		{
			name: "single source",
			args: []string{"backup", "/Users/alice/docs"},
			want: []string{"/Users/alice/docs"},
		},
		{
			name: "multiple sources",
			args: []string{"backup", "/a", "/b", "/c"},
			want: []string{"/a", "/b", "/c"},
		},
		{
			name: "skips value flag",
			args: []string{"backup", "--tag", "daily", "/data"},
			want: []string{"/data"},
		},
		{
			name: "skips short value flag",
			args: []string{"backup", "-t", "daily", "/data"},
			want: []string{"/data"},
		},
		{
			name: "equals form is self contained",
			args: []string{"backup", "--tag=daily", "/data"},
			want: []string{"/data"},
		},
		{
			name: "unknown flag treated as boolean",
			args: []string{"backup", "--dry-run", "/data"},
			want: []string{"/data"},
		},
		{
			name: "multiple flags mixed",
			args: []string{"backup", "--tag", "daily", "--exclude", "*.log", "-n", "/data", "/more"},
			want: []string{"/data", "/more"},
		},
		{
			name: "double dash forces positional",
			args: []string{"backup", "--", "-weird-path"},
			want: []string{filepath.Join(cwd, "-weird-path")},
		},
		{
			name: "relative path normalized",
			args: []string{"backup", "./sub"},
			want: []string{filepath.Join(cwd, "sub")},
		},
		{
			name: "trailing slash normalized",
			args: []string{"backup", "/a/b/"},
			want: []string{"/a/b"},
		},
		{
			name: "no sources",
			args: []string{"backup", "--files-from", "list.txt"},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := Extract(tt.args)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Extract() = %v, want %v", got, tt.want)
			}
		})
	}
}
