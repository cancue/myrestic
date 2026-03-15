package restic

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

// ErrNotFound indicates restic binary could not be located.
var ErrNotFound = errors.New("restic not found")

// FindBinary locates the restic binary.
// Checks MYRESTIC_RESTIC_BINARY env var first, then falls back to PATH lookup.
func FindBinary() (string, error) {
	if override := os.Getenv("MYRESTIC_RESTIC_BINARY"); override != "" {
		if _, err := os.Stat(override); err != nil {
			return "", fmt.Errorf("%w: MYRESTIC_RESTIC_BINARY=%q: %v", ErrNotFound, override, err)
		}
		return override, nil
	}

	path, err := exec.LookPath("restic")
	if err != nil {
		return "", fmt.Errorf("%w in PATH; install: https://restic.net/", ErrNotFound)
	}
	return path, nil
}

// BuildArgs constructs the final argument list for restic.
// If repoPath is non-empty, -r <repoPath> is prepended before the remaining args.
func BuildArgs(binary, repoPath string, args []string) []string {
	result := []string{binary}
	if repoPath != "" {
		result = append(result, "-r", repoPath)
	}
	result = append(result, args...)
	return result
}

// Exec replaces the current process with restic via syscall.Exec.
func Exec(binary, repoPath string, args []string) error {
	finalArgs := BuildArgs(binary, repoPath, args)
	return syscall.Exec(binary, finalArgs, os.Environ())
}
