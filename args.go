package main

import "strings"

// ParsedArgs holds the result of parsing myrestic CLI arguments.
type ParsedArgs struct {
	RepoFlag   string   // value of -r/--repo if provided
	Subcommand string   // first positional argument (e.g., "backup", "repo")
	ResticArgs []string // remaining args for restic (with -r removed)
}

// ParseArgs scans args (os.Args[1:]) and extracts the -r/--repo flag,
// the subcommand, and the remaining arguments for restic.
func ParseArgs(args []string) ParsedArgs {
	var result ParsedArgs
	var resticArgs []string
	pastDoubleDash := false

	for i := 0; i < len(args); i++ {
		arg := args[i]

		if arg == "--" {
			pastDoubleDash = true
			resticArgs = append(resticArgs, arg)
			continue
		}

		if pastDoubleDash {
			resticArgs = append(resticArgs, arg)
			continue
		}

		// Handle -r <value> or --repo <value>
		if (arg == "-r" || arg == "--repo") && i+1 < len(args) {
			result.RepoFlag = args[i+1]
			i++ // skip the value
			continue
		}

		// Handle -r=<value> or --repo=<value>
		if strings.HasPrefix(arg, "-r=") {
			result.RepoFlag = arg[3:]
			continue
		}
		if strings.HasPrefix(arg, "--repo=") {
			result.RepoFlag = arg[7:]
			continue
		}

		// First positional argument is the subcommand
		if result.Subcommand == "" && !strings.HasPrefix(arg, "-") {
			result.Subcommand = arg
		}

		resticArgs = append(resticArgs, arg)
	}

	result.ResticArgs = resticArgs
	return result
}
