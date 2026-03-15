package repo

import (
	"fmt"
	"io"
	"path/filepath"
	"slices"

	"github.com/cancue/myrestic/internal/config"
)

// Set adds or updates a named repository and sets it as active.
func Set(store config.Store, name, path string, w io.Writer) error {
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

	fmt.Fprintf(w, "repository %q set to %s (now active)\n", name, path)
	return nil
}

// List prints all configured repositories in sorted order.
func List(store config.Store, w io.Writer) error {
	cfg, err := store.Load()
	if err != nil {
		return err
	}

	if len(cfg.Repos) == 0 {
		fmt.Fprintln(w, "no repositories configured")
		return nil
	}

	names := make([]string, 0, len(cfg.Repos))
	for name := range cfg.Repos {
		names = append(names, name)
	}
	slices.Sort(names)

	for _, name := range names {
		marker := "  "
		if name == cfg.ActiveRepo {
			marker = "* "
		}
		fmt.Fprintf(w, "%s%s → %s\n", marker, name, cfg.Repos[name])
	}
	return nil
}
