package resolve

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/cancue/myrestic/internal/config"
)

// ErrNoRepoConfigured indicates no repository has been set.
var ErrNoRepoConfigured = errors.New("no repository configured; run 'myrestic repo set --name <name> --path <path>' to set one")

// MismatchError indicates the resolved repo differs from the active one.
type MismatchError struct {
	Saved     string
	Attempted string
}

func (e *MismatchError) Error() string {
	return fmt.Sprintf(
		"repository mismatch detected\n"+
			"  active:   %s\n"+
			"  provided: %s\n\n"+
			"To switch repositories, run:\n"+
			"  myrestic repo set --name <name> --path <path>",
		e.Saved, e.Attempted,
	)
}

// Repo resolves the -r flag value to an absolute repository path.
//   - rFlag == "": use the active repo from config.
//   - rFlag matches a name in config: return the corresponding path.
//   - Otherwise: return rFlag as-is (passthrough).
func Repo(rFlag string, cfg *config.Config) (string, error) {
	if rFlag == "" {
		if cfg.ActiveRepo == "" {
			return "", ErrNoRepoConfigured
		}
		path, ok := cfg.Repos[cfg.ActiveRepo]
		if !ok {
			return "", fmt.Errorf("active repo %q not found in config; run 'myrestic repo set' to fix", cfg.ActiveRepo)
		}
		return path, nil
	}

	if path, ok := cfg.Repos[rFlag]; ok {
		return path, nil
	}

	return rFlag, nil
}

// CheckMismatch returns an error if the resolved repo path differs from the saved active repo path.
// Returns nil if savedPath is empty (first use) or paths match after normalization.
func CheckMismatch(savedPath, resolvedPath string) error {
	if savedPath == "" {
		return nil
	}

	saved := filepath.Clean(savedPath)
	attempted := filepath.Clean(resolvedPath)
	if saved != attempted {
		return &MismatchError{Saved: saved, Attempted: attempted}
	}

	return nil
}
