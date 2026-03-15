package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

const (
	ExitNoRepo    = 10
	ExitMismatch  = 11
	ExitBadConfig = 12
	ExitNoRestic  = 13
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		var me *MismatchError
		if errors.As(err, &me) {
			os.Exit(ExitMismatch)
		}
		if errors.Is(err, ErrNoRepoConfigured) {
			os.Exit(ExitNoRepo)
		}
		os.Exit(1)
	}
}

func run() error {
	parsed := ParseArgs(os.Args[1:])

	// Handle myrestic's own commands
	switch parsed.Subcommand {
	case "repo":
		return handleRepo(parsed.ResticArgs)
	case "help", "":
		if parsed.Subcommand == "" && parsed.RepoFlag == "" {
			printUsage()
			return nil
		}
		if parsed.Subcommand == "help" {
			printUsage()
			return nil
		}
	case "version":
		fmt.Println("myrestic v0.1.0")
		return nil
	}

	// Everything else: proxy to restic
	return handleResticProxy(parsed)
}

func handleRepo(args []string) error {
	dir, err := DefaultConfigDir()
	if err != nil {
		return err
	}
	store := NewFileStore(dir)

	// Parse repo subcommand: "repo set --name X --path Y" or "repo list"
	// args here is ["repo", ...] — skip "repo" itself
	subArgs := dropFirst(args, "repo")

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
		return RunRepoSet(store, name, path)
	case "list":
		return RunRepoList(store)
	default:
		printRepoUsage()
		return nil
	}
}

func handleResticProxy(parsed ParsedArgs) error {
	dir, err := DefaultConfigDir()
	if err != nil {
		return err
	}
	store := NewFileStore(dir)

	cfg, err := store.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	resolvedPath, err := ResolveRepo(parsed.RepoFlag, cfg)
	if err != nil {
		return err
	}

	// Mismatch guard: check against the active repo's path
	if cfg.ActiveRepo != "" {
		if activePath, ok := cfg.Repos[cfg.ActiveRepo]; ok {
			if err := CheckMismatch(activePath, resolvedPath); err != nil {
				return err
			}
		}
	}

	// Auto-remember on backup
	if parsed.Subcommand == "backup" {
		if err := autoSaveRepo(store, cfg, resolvedPath); err != nil {
			return fmt.Errorf("saving repo config: %w", err)
		}
	}

	// Find and exec restic
	resticBin, err := FindRestic()
	if err != nil {
		return err
	}

	// syscall.Exec replaces this process — nothing after this runs
	return ExecRestic(resticBin, resolvedPath, parsed.ResticArgs)
}

// autoSaveRepo persists the resolved repo path if it's new or not yet active.
func autoSaveRepo(store Store, cfg *Config, resolvedPath string) error {
	// Check if this path is already a known repo
	for name, path := range cfg.Repos {
		if path == resolvedPath {
			if cfg.ActiveRepo != name {
				cfg.ActiveRepo = name
				return store.Save(cfg)
			}
			return nil
		}
	}

	// New repo — generate a name from the path
	name := generateRepoName(resolvedPath, cfg)
	cfg.Repos[name] = resolvedPath
	cfg.ActiveRepo = name
	return store.Save(cfg)
}

// generateRepoName creates a short name from the repo path.
func generateRepoName(path string, cfg *Config) string {
	// Use the last path component as the base name
	parts := strings.Split(strings.TrimRight(path, "/"), "/")
	base := parts[len(parts)-1]
	if base == "" {
		base = "repo"
	}

	// Ensure uniqueness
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

// dropFirst removes the first occurrence of target from args.
func dropFirst(args []string, target string) []string {
	for i, a := range args {
		if a == target {
			return append(args[:i], args[i+1:]...)
		}
	}
	return args
}

// parseRepoSetFlags extracts --name and --path values from args.
func parseRepoSetFlags(args []string) (name, path string) {
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--name" && i+1 < len(args):
			name = args[i+1]
			i++
		case args[i] == "--path" && i+1 < len(args):
			path = args[i+1]
			i++
		case strings.HasPrefix(args[i], "--name="):
			name = args[i][7:]
		case strings.HasPrefix(args[i], "--path="):
			path = args[i][7:]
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
