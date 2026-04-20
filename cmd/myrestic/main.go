package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"strings"

	"github.com/cancue/myrestic/internal/args"
	"github.com/cancue/myrestic/internal/config"
	"github.com/cancue/myrestic/internal/repo"
	"github.com/cancue/myrestic/internal/resolve"
	"github.com/cancue/myrestic/internal/restic"
	"github.com/cancue/myrestic/internal/source"
)

const (
	ExitMismatch     = 11
	ExitUnknownRepo  = 12
	ExitNoRestic     = 13
	ExitFlagRequired = 14
	ExitUnmappedSrc  = 15
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(exitCodeFor(err))
	}
}

func exitCodeFor(err error) int {
	var mm *resolve.MismatchError
	if errors.As(err, &mm) {
		return ExitMismatch
	}
	var unk *resolve.UnknownRepoError
	if errors.As(err, &unk) {
		return ExitUnknownRepo
	}
	var unmapped *resolve.UnmappedSourceError
	if errors.As(err, &unmapped) {
		return ExitUnmappedSrc
	}
	if errors.Is(err, resolve.ErrRepoFlagRequired) {
		return ExitFlagRequired
	}
	if errors.Is(err, restic.ErrNotFound) {
		return ExitNoRestic
	}
	return 1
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
	case "help", "":
		printUsage()
		return nil
	case "version":
		fmt.Println("myrestic v0.2.0")
		return nil
	}

	return handleResticProxy(parsed)
}

func handleRepo(rawArgs []string) error {
	store, err := newStore()
	if err != nil {
		return err
	}

	subArgs := rawArgs[1:]
	if len(subArgs) == 0 {
		printRepoUsage()
		return nil
	}

	switch subArgs[0] {
	case "set":
		flags := parseFlags(subArgs[1:], "name", "path")
		if flags["name"] == "" || flags["path"] == "" {
			return fmt.Errorf("usage: myrestic repo set --name <name> --path <path>")
		}
		return repo.Set(store, flags["name"], flags["path"], os.Stdout)
	case "list":
		return repo.List(store, os.Stdout)
	case "remap":
		flags := parseFlags(subArgs[1:], "source", "name")
		if flags["source"] == "" || flags["name"] == "" {
			return fmt.Errorf("usage: myrestic repo remap --source <path> --name <name>")
		}
		return repo.Remap(store, flags["source"], flags["name"], os.Stdout)
	case "mappings":
		return repo.ListMappings(store, os.Stdout)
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

	var repoPath string
	if parsed.Subcommand == "backup" {
		repoPath, err = resolveBackup(store, cfg, parsed)
	} else {
		_, repoPath, err = resolve.RepoRef(parsed.RepoFlag, cfg)
	}
	if err != nil {
		return err
	}

	resticBin, err := restic.FindBinary()
	if err != nil {
		return err
	}

	return restic.Exec(resticBin, repoPath, parsed.ResticArgs)
}

func resolveBackup(store config.Store, cfg *config.Config, parsed args.ParsedArgs) (string, error) {
	sources, err := source.Extract(parsed.ResticArgs)
	if err != nil {
		return "", fmt.Errorf("parsing backup sources: %w", err)
	}

	res, err := resolve.BackupRepo(parsed.RepoFlag, sources, cfg)
	if err != nil {
		return "", err
	}

	if res.NewRepo {
		cfg.Repos[res.RepoName] = res.RepoPath
	}
	maps.Copy(cfg.Mappings, res.NewMappings)

	if res.NewRepo || len(res.NewMappings) > 0 {
		if err := store.Save(cfg); err != nil {
			return "", fmt.Errorf("saving config: %w", err)
		}
	}

	return res.RepoPath, nil
}

// parseFlags extracts `--<key> <value>` and `--<key>=<value>` forms for each requested key.
// Missing keys are absent from the returned map.
func parseFlags(flagArgs []string, keys ...string) map[string]string {
	result := make(map[string]string)
	for i := 0; i < len(flagArgs); i++ {
		arg := flagArgs[i]
		for _, key := range keys {
			long := "--" + key
			if arg == long && i+1 < len(flagArgs) {
				result[key] = flagArgs[i+1]
				i++
				break
			}
			if v, ok := strings.CutPrefix(arg, long+"="); ok {
				result[key] = v
				break
			}
		}
	}
	return result
}

func printUsage() {
	fmt.Print(`myrestic - restic wrapper with automatic repository management

Usage:
  myrestic backup <path> [flags]           Backup; repo auto-resolved from source mapping
  myrestic -r <name|path> backup <path>    Backup to a specific repo (registers the mapping)
  myrestic -r <name|path> <command> ...    Run any restic command (-r is required)
  myrestic repo set --name N --path P      Register or update a repository alias
  myrestic repo list                       List configured repositories
  myrestic repo remap --source P --name N  Change the repo a source is mapped to
  myrestic repo mappings                   List all source → repo mappings
  myrestic version                         Show myrestic version
  myrestic help                            Show this help
`)
}

func printRepoUsage() {
	fmt.Print(`Usage:
  myrestic repo set --name <name> --path <path>      Register or update a repository alias
  myrestic repo list                                  List configured repositories
  myrestic repo remap --source <path> --name <name>  Change the repo a source is mapped to
  myrestic repo mappings                              List all source → repo mappings
`)
}
