package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cancue/myrestic/internal/args"
	"github.com/cancue/myrestic/internal/config"
	"github.com/cancue/myrestic/internal/repo"
	"github.com/cancue/myrestic/internal/resolve"
	"github.com/cancue/myrestic/internal/restic"
)

const (
	ExitNoRepo   = 10
	ExitMismatch = 11
	ExitNoRestic = 13
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		var me *resolve.MismatchError
		if errors.As(err, &me) {
			os.Exit(ExitMismatch)
		}
		if errors.Is(err, resolve.ErrNoRepoConfigured) {
			os.Exit(ExitNoRepo)
		}
		if errors.Is(err, restic.ErrNotFound) {
			os.Exit(ExitNoRestic)
		}
		os.Exit(1)
	}
}

func newStore() (config.Store, error) {
	dir, err := config.DefaultConfigDir()
	if err != nil {
		return nil, err
	}
	return config.NewFileStore(dir), nil
}

func run() error {
	parsed := args.Parse(os.Args[1:])

	switch parsed.Subcommand {
	case "repo":
		return handleRepo(parsed.ResticArgs)
	case "help":
		printUsage()
		return nil
	case "":
		if parsed.RepoFlag == "" {
			printUsage()
			return nil
		}
	case "version":
		fmt.Println("myrestic v0.1.0")
		return nil
	}

	return handleResticProxy(parsed)
}

func handleRepo(rawArgs []string) error {
	store, err := newStore()
	if err != nil {
		return err
	}

	subArgs := rawArgs[1:] // drop "repo" itself

	if len(subArgs) == 0 {
		printRepoUsage()
		return nil
	}

	switch subArgs[0] {
	case "set":
		name, path := parseRepoSetFlags(subArgs[1:])
		if name == "" || path == "" {
			return fmt.Errorf("usage: myrestic repo set --name <name> --path <path>")
		}
		return repo.Set(store, name, path, os.Stdout)
	case "list":
		return repo.List(store, os.Stdout)
	default:
		printRepoUsage()
		return nil
	}
}

func handleResticProxy(parsed args.ParsedArgs) error {
	store, err := newStore()
	if err != nil {
		return err
	}

	cfg, err := store.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	resolvedPath, err := resolve.Repo(parsed.RepoFlag, cfg)
	if err != nil {
		return err
	}

	if cfg.ActiveRepo != "" {
		if activePath, ok := cfg.Repos[cfg.ActiveRepo]; ok {
			if err := resolve.CheckMismatch(activePath, resolvedPath); err != nil {
				return err
			}
		}
	}

	if parsed.Subcommand == "backup" {
		if err := autoSaveRepo(store, cfg, resolvedPath); err != nil {
			return fmt.Errorf("saving repo config: %w", err)
		}
	}

	resticBin, err := restic.FindBinary()
	if err != nil {
		return err
	}

	return restic.Exec(resticBin, resolvedPath, parsed.ResticArgs)
}

func autoSaveRepo(store config.Store, cfg *config.Config, resolvedPath string) error {
	cleanPath := filepath.Clean(resolvedPath)

	for name, path := range cfg.Repos {
		if filepath.Clean(path) == cleanPath {
			if cfg.ActiveRepo != name {
				cfg.ActiveRepo = name
				return store.Save(cfg)
			}
			return nil
		}
	}

	name := generateRepoName(cleanPath, cfg)
	cfg.Repos[name] = cleanPath
	cfg.ActiveRepo = name
	return store.Save(cfg)
}

func generateRepoName(path string, cfg *config.Config) string {
	base := filepath.Base(path)
	if base == "" || base == "." || base == "/" {
		base = "repo"
	}

	candidate := base
	counter := 1
	for {
		if _, exists := cfg.Repos[candidate]; !exists {
			return candidate
		}
		counter++
		candidate = fmt.Sprintf("%s-%d", base, counter)
	}
}

func parseRepoSetFlags(flagArgs []string) (name, path string) {
	for i := 0; i < len(flagArgs); i++ {
		switch {
		case flagArgs[i] == "--name" && i+1 < len(flagArgs):
			name = flagArgs[i+1]
			i++
		case flagArgs[i] == "--path" && i+1 < len(flagArgs):
			path = flagArgs[i+1]
			i++
		default:
			if v, ok := strings.CutPrefix(flagArgs[i], "--name="); ok {
				name = v
			}
			if v, ok := strings.CutPrefix(flagArgs[i], "--path="); ok {
				path = v
			}
		}
	}
	return
}

func printUsage() {
	fmt.Print(`myrestic - restic wrapper with automatic repository management

Usage:
  myrestic <restic-command> [flags]    Proxy to restic with saved -r
  myrestic -r <name|path> <command>    Use named or explicit repo
  myrestic repo set --name N --path P  Set/switch active repository
  myrestic repo list                   List configured repositories
  myrestic version                     Show myrestic version
  myrestic help                        Show this help
`)
}

func printRepoUsage() {
	fmt.Print(`Usage:
  myrestic repo set --name <name> --path <path>  Set/switch active repository
  myrestic repo list                              List configured repositories
`)
}
