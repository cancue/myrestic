# Project Overview

**myrestic** is a CLI wrapper around [restic](https://restic.net/) that eliminates the repetitive `-r <repo>` flag from every command.

## How It Works

myrestic transparently proxies all arguments to the real `restic` binary, injecting the `-r` flag automatically based on saved repository configuration stored in `~/.myrestic`.

### Repository Resolution

A repository entry consists of a **name** (alias) and an absolute **path**. The `-r` flag is resolved in the following order:

1. **No `-r` provided** — use the last-used repository path from `~/.myrestic`.
2. **`-r <name>` provided** — look up the name in `~/.myrestic` and substitute the corresponding absolute path.
3. **`-r <path>` provided (not a known name)** — pass the value through to restic as-is.

### Auto-Remember on Backup

When `myrestic backup` is executed, the resolved repository path is persisted to `~/.myrestic` so subsequent commands can omit `-r` entirely.

### Repository Mismatch Guard

If a previously saved repository path exists and the newly resolved `-r` value differs, myrestic **must not proceed**. It logs the conflict and exits immediately to prevent accidental operations against the wrong repository.

### Repository Switch Command

To intentionally change the active repository, myrestic provides a dedicated command:

```
myrestic repo set --name <name> --path <absolute-path>
```

This updates (or creates) the named repository entry in `~/.myrestic` and sets it as the active repository.

## Tech Stack

- Language: Go
- Config location: `~/.myrestic`
