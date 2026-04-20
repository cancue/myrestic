// Package repo implements the `myrestic repo ...` subcommands for managing
// named repositories and their source-path mappings.
package repo

import (
	"fmt"
	"io"
	"path/filepath"
	"slices"

	"github.com/cancue/myrestic/internal/config"
	"github.com/cancue/myrestic/internal/source"
)

// Set adds or updates a named repository.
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

	if err := store.Save(cfg); err != nil {
		return err
	}

	fmt.Fprintf(w, "repository %q set to %s\n", name, path)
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
		fmt.Fprintf(w, "%s → %s\n", name, cfg.Repos[name])
	}
	return nil
}

// Remap updates the repository a source path is mapped to.
// The repo alias must already be registered via Set.
func Remap(store config.Store, sourcePath, repoName string, w io.Writer) error {
	cfg, err := store.Load()
	if err != nil {
		return err
	}

	if _, ok := cfg.Repos[repoName]; !ok {
		return fmt.Errorf("repository %q not registered; run 'myrestic repo set --name %s --path <path>' first", repoName, repoName)
	}

	key, err := source.Normalize(sourcePath)
	if err != nil {
		return fmt.Errorf("normalizing source path: %w", err)
	}

	prev, had := cfg.Mappings[key]
	cfg.Mappings[key] = repoName

	if err := store.Save(cfg); err != nil {
		return err
	}

	if had {
		fmt.Fprintf(w, "source %s remapped: %s → %s\n", key, prev, repoName)
	} else {
		fmt.Fprintf(w, "source %s mapped to %s\n", key, repoName)
	}
	return nil
}

// ListMappings prints all source → repo mappings in sorted source-path order.
func ListMappings(store config.Store, w io.Writer) error {
	cfg, err := store.Load()
	if err != nil {
		return err
	}

	if len(cfg.Mappings) == 0 {
		fmt.Fprintln(w, "no source mappings")
		return nil
	}

	keys := make([]string, 0, len(cfg.Mappings))
	for k := range cfg.Mappings {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	for _, k := range keys {
		fmt.Fprintf(w, "%s → %s\n", k, cfg.Mappings[k])
	}
	return nil
}
