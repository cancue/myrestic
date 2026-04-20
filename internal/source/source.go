// Package source extracts backup source paths from a restic backup command line
// and normalizes them for use as mapping keys.
package source

import (
	"path/filepath"
	"strings"
)

// backupValueFlags lists restic backup flags that consume the next argument as a value.
// Flags not in this set (including unknown ones) are treated as boolean — they do not
// consume the next argument. The "--flag=value" form is always self-contained regardless.
var backupValueFlags = map[string]bool{
	// Backup-specific
	"-e":                    true,
	"--exclude":             true,
	"--exclude-file":        true,
	"--exclude-if-present":  true,
	"--exclude-larger-than": true,
	"--files-from":          true,
	"--files-from-raw":      true,
	"--files-from-verbatim": true,
	"--parent":              true,
	"--read-concurrency":    true,
	"--stdin-filename":      true,
	"--stdin-from-command":  true,
	"-g":                    true,
	"--group-by":            true,
	"-H":                    true,
	"--host":                true,
	"--time":                true,
	"-t":                    true,
	"--tag":                 true,

	// Global flags accepted on any restic subcommand
	"-r":                 true,
	"--repo":             true,
	"--repository-file":  true,
	"-p":                 true,
	"--password-file":    true,
	"--password-command": true,
	"--cache-dir":        true,
	"--key-hint":         true,
	"--limit-download":   true,
	"--limit-upload":     true,
	"-o":                 true,
	"--option":           true,
	"--tls-client-cert":  true,
}

// Normalize converts a user-provided source path to its canonical form for mapping lookups.
// It resolves to an absolute path and cleans redundant separators/components.
// Symlinks are NOT resolved: restic treats a symlink and its target as distinct content.
func Normalize(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.Clean(abs), nil
}

// Extract returns the normalized source paths from a restic backup argument list.
// args must start with the "backup" subcommand; otherwise Extract returns nil.
// Flags and their values are skipped. Positional args (and everything after "--")
// are treated as source paths.
func Extract(args []string) ([]string, error) {
	if len(args) == 0 || args[0] != "backup" {
		return nil, nil
	}

	var sources []string
	pastDoubleDash := false

	for i := 1; i < len(args); i++ {
		arg := args[i]

		if pastDoubleDash {
			s, err := Normalize(arg)
			if err != nil {
				return nil, err
			}
			sources = append(sources, s)
			continue
		}

		if arg == "--" {
			pastDoubleDash = true
			continue
		}

		if strings.HasPrefix(arg, "-") {
			// "--flag=value" form is self-contained.
			if strings.Contains(arg, "=") {
				continue
			}
			// Known value-taking flags consume the next argument.
			if backupValueFlags[arg] && i+1 < len(args) {
				i++
			}
			continue
		}

		s, err := Normalize(arg)
		if err != nil {
			return nil, err
		}
		sources = append(sources, s)
	}

	return sources, nil
}
