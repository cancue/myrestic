package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// RunRepoSet adds or updates a named repository and sets it as active.
func RunRepoSet(store Store, name, path string) error {
	if !filepath.IsAbs(path) {
		return fmt.Errorf("path must be absolute, got %q", path)
	}

	path = filepath.Clean(path)

	cfg, err := store.Load()
	if err != nil {
		return err
	}

	cfg.Repos[name] = path
	cfg.ActiveRepo = name

	if err := store.Save(cfg); err != nil {
		return err
	}

	fmt.Fprintf(os.Stdout, "repository %q set to %s (now active)\n", name, path)
	return nil
}

// RunRepoList prints all configured repositories.
func RunRepoList(store Store) error {
	cfg, err := store.Load()
	if err != nil {
		return err
	}

	if len(cfg.Repos) == 0 {
		fmt.Fprintln(os.Stdout, "no repositories configured")
		return nil
	}

	for name, path := range cfg.Repos {
		marker := "  "
		if name == cfg.ActiveRepo {
			marker = "* "
		}
		fmt.Fprintf(os.Stdout, "%s%s → %s\n", marker, name, path)
	}
	return nil
}
