// Package resolve determines which repository a given myrestic invocation targets.
package resolve

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/cancue/myrestic/internal/config"
)

// ErrRepoFlagRequired indicates the command needs an explicit -r <name|path> but none was given.
var ErrRepoFlagRequired = errors.New("this command requires -r <name|path>")

// UnknownRepoError indicates the -r value is neither a known alias nor an absolute path.
type UnknownRepoError struct {
	Ref string
}

func (e *UnknownRepoError) Error() string {
	return fmt.Sprintf(
		"unknown repository %q; register it with 'myrestic repo set --name <name> --path <path>' or pass an absolute path",
		e.Ref,
	)
}

// UnmappedSourceError indicates a backup source has no recorded mapping and no -r was provided.
type UnmappedSourceError struct {
	Source string
}

func (e *UnmappedSourceError) Error() string {
	return fmt.Sprintf(
		"no repository mapping for source %q\n"+
			"To register, specify -r on this backup:\n"+
			"  myrestic -r <name|path> backup %s",
		e.Source, e.Source,
	)
}

// MismatchError indicates a source's existing mapping disagrees with the requested repo.
// Source is empty when the mismatch is between mappings of different sources (no -r supplied).
type MismatchError struct {
	Source        string
	MappedName    string
	MappedPath    string
	RequestedName string
	RequestedPath string
}

func (e *MismatchError) Error() string {
	if e.Source == "" {
		return fmt.Sprintf(
			"backup sources map to different repositories\n"+
				"  one source is mapped to: %s (%s)\n"+
				"  another to:              %s (%s)\n"+
				"Split the backup, or remap one source:\n"+
				"  myrestic repo remap --source <path> --name <name>",
			e.MappedName, e.MappedPath, e.RequestedName, e.RequestedPath,
		)
	}
	return fmt.Sprintf(
		"source %q is already mapped to a different repository\n"+
			"  mapped:    %s (%s)\n"+
			"  requested: %s (%s)\n"+
			"To change the mapping, run:\n"+
			"  myrestic repo remap --source %s --name %s",
		e.Source,
		e.MappedName, e.MappedPath,
		e.RequestedName, e.RequestedPath,
		e.Source, e.RequestedName,
	)
}

// RepoRef resolves -r to (name, absolutePath) for non-backup commands.
// -r is required. The value must be a known alias or an absolute path.
// When -r is an absolute path that matches an existing repo, the known alias
// is returned; otherwise name is empty.
func RepoRef(rFlag string, cfg *config.Config) (name, path string, err error) {
	if rFlag == "" {
		return "", "", ErrRepoFlagRequired
	}
	return lookupRepo(rFlag, cfg)
}

// BackupResolution describes the outcome of resolving a backup invocation.
type BackupResolution struct {
	RepoName    string
	RepoPath    string
	NewRepo     bool
	NewMappings map[string]string // nil when no new mappings to persist
}

// BackupRepo resolves which repo a backup invocation should target.
//
// Contract:
//
//   - rFlag empty:
//     sources must all be mapped to the same repo, which is returned.
//     Any unmapped source yields *UnmappedSourceError.
//     Mixed mappings yield *MismatchError (Source=="").
//     Empty sources yields ErrRepoFlagRequired.
//   - rFlag set:
//     Must resolve to a known alias or absolute path (else *UnknownRepoError).
//     Every mapped source must already point to the same repo (else *MismatchError).
//     Unmapped sources are added to NewMappings.
//     An absolute-path rFlag not matching any existing repo triggers NewRepo=true
//     with an auto-generated alias.
func BackupRepo(rFlag string, sources []string, cfg *config.Config) (*BackupResolution, error) {
	if rFlag == "" {
		return inferFromMappings(sources, cfg)
	}

	reqName, reqPath, newRepo, err := resolveFlagForBackup(rFlag, cfg)
	if err != nil {
		return nil, err
	}

	var newMappings map[string]string
	for _, src := range sources {
		existing, ok := cfg.Mappings[src]
		if !ok {
			if newMappings == nil {
				newMappings = make(map[string]string)
			}
			newMappings[src] = reqName
			continue
		}
		if existing == reqName {
			continue
		}
		return nil, &MismatchError{
			Source:        src,
			MappedName:    existing,
			MappedPath:    cfg.Repos[existing],
			RequestedName: reqName,
			RequestedPath: reqPath,
		}
	}

	return &BackupResolution{
		RepoName:    reqName,
		RepoPath:    reqPath,
		NewRepo:     newRepo,
		NewMappings: newMappings,
	}, nil
}

func inferFromMappings(sources []string, cfg *config.Config) (*BackupResolution, error) {
	if len(sources) == 0 {
		return nil, ErrRepoFlagRequired
	}

	var chosen string
	for _, src := range sources {
		mapped, ok := cfg.Mappings[src]
		if !ok {
			return nil, &UnmappedSourceError{Source: src}
		}
		if chosen == "" {
			chosen = mapped
			continue
		}
		if mapped != chosen {
			return nil, &MismatchError{
				MappedName:    chosen,
				MappedPath:    cfg.Repos[chosen],
				RequestedName: mapped,
				RequestedPath: cfg.Repos[mapped],
			}
		}
	}

	path, ok := cfg.Repos[chosen]
	if !ok {
		return nil, fmt.Errorf(
			"mapped repo %q missing from config; run 'myrestic repo set --name %s --path <path>' to restore it",
			chosen, chosen,
		)
	}

	return &BackupResolution{
		RepoName: chosen,
		RepoPath: path,
	}, nil
}

// lookupRepo resolves rFlag to an existing repo alias and path.
// When rFlag is an absolute path not matching any registered repo, name is empty
// and path is the cleaned input — the caller decides whether to auto-register.
func lookupRepo(rFlag string, cfg *config.Config) (name, path string, err error) {
	if p, ok := cfg.Repos[rFlag]; ok {
		return rFlag, p, nil
	}
	if filepath.IsAbs(rFlag) {
		clean := filepath.Clean(rFlag)
		if n, ok := findRepoByPath(cfg, clean); ok {
			return n, clean, nil
		}
		return "", clean, nil
	}
	return "", "", &UnknownRepoError{Ref: rFlag}
}

func resolveFlagForBackup(rFlag string, cfg *config.Config) (name, path string, newRepo bool, err error) {
	name, path, err = lookupRepo(rFlag, cfg)
	if err != nil || name != "" {
		return name, path, false, err
	}
	return generateRepoName(path, cfg), path, true, nil
}

// findRepoByPath returns the alias whose path equals cleanPath.
// Paths in cfg.Repos are already cleaned on write (see repo.Set and resolveFlagForBackup).
func findRepoByPath(cfg *config.Config, cleanPath string) (string, bool) {
	for name, p := range cfg.Repos {
		if p == cleanPath {
			return name, true
		}
	}
	return "", false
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
