# myrestic

A thin CLI wrapper around [restic](https://restic.net/) that remembers your `-r` flag.

## Install

```bash
go install github.com/cancue/myrestic/cmd/myrestic@latest
```

## Usage

```bash
# Register a repository
myrestic repo set --name home --path /Volumes/Backup/home-restic

# Backup — myrestic injects -r automatically
myrestic backup ~/Documents

# All restic commands work — -r is always filled in
myrestic snapshots
myrestic restore latest --target ~/restore

# Use a named repo explicitly
myrestic -r work snapshots

# List configured repositories (* = active)
myrestic repo list
```

## How it works

myrestic stores named repositories in `~/.myrestic/config.toml` and resolves the `-r` flag automatically:

| You type | myrestic does |
|---|---|
| `myrestic snapshots` | Uses the last active repo |
| `myrestic -r home snapshots` | Looks up `home` in config, injects the path |
| `myrestic -r /abs/path snapshots` | Passes `/abs/path` through to restic |

On `backup`, myrestic saves the resolved repo so subsequent commands can omit `-r`.

### Mismatch guard

If the resolved repo differs from the saved active repo, myrestic refuses to proceed and exits — preventing accidental operations on the wrong repository. Use `myrestic repo set` to switch intentionally.

## Config

`~/.myrestic/config.toml`:

```toml
active_repo = "home"

[repos]
home = "/Volumes/Backup/home-restic"
work = "/Volumes/Backup/work-restic"
```

## License

MIT
