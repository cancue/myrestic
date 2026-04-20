# myrestic

A thin CLI wrapper around [restic](https://restic.net/) that picks the right `-r` for you — by remembering which repository each source was backed up to.

## Install

```bash
go install github.com/cancue/myrestic/cmd/myrestic@latest
```

## Usage

```bash
# Register a repository alias
myrestic repo set --name home --path /Volumes/Backup/home-restic

# First backup of a source: specify -r once; the source → repo mapping is saved
myrestic -r home backup ~/Documents

# Subsequent backups of the same source: -r is auto-resolved from the mapping
myrestic backup ~/Documents

# Any non-backup restic command requires -r <name>
myrestic -r home snapshots
myrestic -r home restore latest --target ~/restore

# Change which repo a source is mapped to (explicit, intentional)
myrestic repo remap --source ~/Documents --name archive

# List repos and mappings
myrestic repo list
myrestic repo mappings
```

## How it works

myrestic stores two things in `~/.myrestic/config.toml`:

- **Repos** — named aliases pointing to absolute repository paths.
- **Mappings** — for each source path you've backed up, the repo alias that backup went to.

### `backup` resolution

| Situation | Behavior |
|---|---|
| Source already mapped, no `-r` | Uses the mapped repo automatically |
| Source not mapped, `-r <name\|path>` given | Backs up and records the mapping |
| Source not mapped, no `-r` | Errors out, tells you to pass `-r` |
| Source mapped to repo A, `-r B` given | **Blocked.** Use `repo remap` to change intentionally |
| Multiple sources with different mappings | **Blocked.** Backup one at a time or remap |

Source paths are normalized with `filepath.Abs` + `filepath.Clean`, so `./docs`, `/Users/me/docs`, and `/Users/me/docs/` all key the same mapping. Symlinks are **not** resolved — restic treats a symlink and its target as distinct content.

### Non-`backup` commands

`-r <name>` is required. There is no implicit "current repo" — you always say which one you mean. Pass an alias or an absolute path.

### `-r` with an unregistered absolute path

If you run `myrestic -r /new/abs/path backup ~/foo`, myrestic auto-registers the path under an alias derived from its basename (collisions get `-2`, `-3`, …) and saves the mapping.

## Config

`~/.myrestic/config.toml`:

```toml
[repos]
home = "/Volumes/Backup/home-restic"
work = "/Volumes/Backup/work-restic"

[mappings]
"/Users/alice/Documents" = "home"
"/Users/alice/Code"      = "work"
```

## Exit codes

| Code | Meaning |
|---:|---|
| 11 | Mapping mismatch — run `repo remap` |
| 12 | Unknown repo alias |
| 13 | restic binary not found |
| 14 | `-r` required for this command |
| 15 | Source has no mapping; pass `-r` to register |

## License

MIT
