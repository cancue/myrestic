package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

// FindRestic locates the restic binary.
// Checks MYRESTIC_RESTIC_BINARY env var first, then falls back to PATH lookup.
func FindRestic() (string, error) {
	if override := os.Getenv("MYRESTIC_RESTIC_BINARY"); override != "" {
		if _, err := os.Stat(override); err != nil {
			return "", fmt.Errorf("MYRESTIC_RESTIC_BINARY=%q not found: %w", override, err)
		}
		return override, nil
	}

	path, err := exec.LookPath("restic")
	if err != nil {
		return "", fmt.Errorf("restic not found in PATH; install: https://restic.net/")
	}
	return path, nil
}

// BuildResticArgs constructs the final argument list for restic.
// If repoPath is non-empty, -r <repoPath> is prepended before the remaining args.
func BuildResticArgs(repoPath string, args []string) []string {
	result := []string{"restic"}
	if repoPath != "" {
		result = append(result, "-r", repoPath)
	}
	result = append(result, args...)
	return result
}

// ExecRestic replaces the current process with restic via syscall.Exec.
func ExecRestic(binary, repoPath string, args []string) error {
	finalArgs := BuildResticArgs(repoPath, args)
	return syscall.Exec(binary, finalArgs, os.Environ())
}
