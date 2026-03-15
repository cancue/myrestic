package args

import "strings"

// ParsedArgs holds the result of parsing myrestic CLI arguments.
type ParsedArgs struct {
	RepoFlag   string   // value of -r/--repo if provided
	Subcommand string   // first positional argument (e.g., "backup", "repo")
	ResticArgs []string // remaining args for restic (with -r removed)
}

// Parse scans args (os.Args[1:]) and extracts the -r/--repo flag,
// the subcommand, and the remaining arguments for restic.
func Parse(args []string) ParsedArgs {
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
		if v, ok := strings.CutPrefix(arg, "-r="); ok {
			result.RepoFlag = v
			continue
		}
		if v, ok := strings.CutPrefix(arg, "--repo="); ok {
			result.RepoFlag = v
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
