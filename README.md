# gh-wt

A [GitHub CLI](https://cli.github.com/) extension that wraps `git worktree`
with GitHub-aware conveniences. Every subcommand mirrors its `git worktree`
counterpart so existing muscle memory carries over — and there's room to
layer PR/CI awareness on top.

## Installation

```bash
gh extension install vaibhavjain-in/gh-wt
```

To upgrade later:

```bash
gh extension upgrade wt
```

## Local development

```bash
git clone https://github.com/vaibhavjain-in/gh-wt
cd gh-wt
go build -o gh-wt .

# Install your local build as the active gh extension
gh extension install .
```

After local install, run `gh wt --help` to confirm.

## Command overview

| Command         | Built-in aliases    | Purpose                                                    | Underlying git command |
| --------------- | ------------------- | ---------------------------------------------------------- | ---------------------- |
| `gh wt add`     | `a`, `new`          | Create a new worktree at a path                            | `git worktree add`     |
| `gh wt list`    | `ls`                | List worktrees with path, HEAD, branch, and lock status    | `git worktree list`    |
| `gh wt lock`    | `lk`                | Prevent a worktree from being pruned/moved/removed         | `git worktree lock`    |
| `gh wt move`    | `mv`                | Move a worktree to a new location                          | `git worktree move`    |
| `gh wt prune`   | `gc`                | Remove admin files for stale worktrees                     | `git worktree prune`   |
| `gh wt remove`  | `rm`                | Remove a worktree                                          | `git worktree remove`  |
| `gh wt repair`  | `fix`               | Repair worktree admin files after the repo or wt has moved | `git worktree repair`  |
| `gh wt unlock`  | `ul`, `unlk`        | Unlock a previously locked worktree                        | `git worktree unlock`  |

Run `gh wt <command> --help` for the full flag list and examples.

---

## Shortcuts

Two layers of shortcuts are available: in-binary aliases that ship with the
extension, and optional one-word top-level aliases you can register with
`gh alias`.

### Built-in aliases (no setup)

These are baked into the extension, so they work the moment it's installed:

```bash
gh wt a   ../hotfix              # gh wt add
gh wt ls                         # gh wt list
gh wt lk  ../release-1.x         # gh wt lock
gh wt mv  ../old ../new          # gh wt move
gh wt gc  --dry-run              # gh wt prune
gh wt rm  ../feature             # gh wt remove
gh wt fix                        # gh wt repair
gh wt ul  ../release-1.x         # gh wt unlock
```

### One-word top-level aliases (opt-in)

If you'd rather type `gh wta` than `gh wt a`, register one-word aliases via
`gh alias`. Run this once and they persist across sessions:

```bash
gh alias set wta  'wt add'
gh alias set wtls 'wt list'
gh alias set wtlk 'wt lock'
gh alias set wtmv 'wt move'
gh alias set wtgc 'wt prune'
gh alias set wtrm 'wt remove'
gh alias set wtfix 'wt repair'
gh alias set wtul 'wt unlock'
```

These are managed by `gh` itself (`gh alias list`, `gh alias delete <name>`),
not by this extension. Pick whichever names suit your habits — the recipes
above are just suggestions.

---

## Commands

### `gh wt add`

**Aliases:** `a`, `new`

Create a worktree at `<path>` and check out `<commit-ish>` into it.

```
gh wt add [flags] <path> [<commit-ish>]
```

| Flag                         | Description                                                          |
| ---------------------------- | -------------------------------------------------------------------- |
| `-f`, `--force`              | Override safety checks (e.g. branch already checked out elsewhere).  |
| `--detach`                   | Detach HEAD in the new worktree.                                     |
| `--no-checkout`              | Skip the file checkout in the new worktree.                          |
| `--lock`                     | Lock the new worktree immediately.                                   |
| `--reason <string>`          | Reason string stored alongside `--lock`.                             |
| `--orphan`                   | Create the worktree on a new orphan branch.                          |
| `-b`, `--branch <name>`      | Local branch name for the worktree (overrides default).              |
| `-B`, `--force-branch <name>`| Like `-b`, but reset `<name>` if it already exists.                  |
| `--track`                    | Set upstream when creating a branch from a remote ref.               |
| `--no-track`                 | Do not set upstream, even if `branch.autoSetupMerge` is true.        |
| `--guess-remote`             | Guess a remote-tracking branch when no commit-ish is given.          |
| `-q`, `--quiet`              | Suppress feedback messages.                                          |
| `--pr <number>`              | Create the worktree from GitHub pull request `<number>`.             |

`-b`/`-B` are mutually exclusive, as are `--track`/`--no-track`. `--pr` is
mutually exclusive with `--detach`, `--orphan`, `-B`, `--track`, `--no-track`,
and `--guess-remote` (since `--pr` decides the branch and commit-ish itself).

#### `--pr <number>`

Fetches the PR's head ref from GitHub via `refs/pull/<number>/head`, creates a
local branch from it, and lays down a worktree at `<path>` checked out on that
branch. Works for both same-repo PRs and PRs opened from forks.

- The local branch name defaults to the PR's head branch name; pass
  `-b/--branch <name>` to override.
- The fetch is **forced** (`+refs/pull/<n>/head:refs/heads/<branch>`), which
  matches `gh pr checkout` behaviour. If you have local edits on a branch that
  shares the PR's head name, pass `--branch <other-name>` to avoid clobbering
  them. A safer non-force mode is on the roadmap.
- Assumes `origin` points at the base repo (the common single-remote setup).
  Smarter remote detection for fork-heavy workflows is on the roadmap.

**Examples**

```bash
# New branch off HEAD, worktree at ../hotfix
gh wt add ../hotfix

# Check out an existing branch in a new worktree
gh wt add ../feature feature-branch

# Throwaway worktree with detached HEAD
gh wt add --detach ../scratch

# Worktree from a GitHub pull request (defaults the local branch to the
# PR's head ref name)
gh wt add --pr 123 ../review-pr-123

# Same, but override the local branch name
gh wt add --pr 123 --branch pr-123 ../review-pr-123
```

> **Roadmap:** `--issue <number>` to spin up a branch named after an issue;
> safer non-force fetch mode; smarter remote selection for fork PRs.

---

### `gh wt list`

**Aliases:** `ls`

List each worktree along with its path, the commit checked out, the branch
(if any), and lock status.

```
gh wt list [flags]
```

| Flag                | Description                                                 |
| ------------------- | ----------------------------------------------------------- |
| `-v`, `--verbose`   | Show extra information about each worktree.                 |
| `--porcelain`       | Output in a stable, machine-readable format for scripts.    |
| `-z`, `--null`      | Terminate records with NUL (use with `--porcelain`).        |
| `--expire <time>`   | With `--verbose`, annotate worktrees considered prunable.   |

`--verbose` and `--porcelain` are mutually exclusive.

**Examples**

```bash
gh wt list
gh wt list --porcelain
gh wt list -v --expire 90.days.ago
```

> **Roadmap:** in non-porcelain mode, annotate each worktree with its PR number,
> PR state (open/merged/closed), and latest CI status.

---

### `gh wt lock`

**Aliases:** `lk`

Lock a worktree so it can't be pruned, moved, or removed. Useful when the
worktree lives on removable media or a network share that is sometimes
unmounted.

```
gh wt lock [--reason <string>] <worktree>
```

| Flag                 | Description                              |
| -------------------- | ---------------------------------------- |
| `--reason <string>`  | Human-readable reason for the lock.      |

**Examples**

```bash
gh wt lock ../release-1.x
gh wt lock --reason "on external SSD" ../release-1.x
```

---

### `gh wt move`

**Aliases:** `mv`

Move a worktree to a new location. The worktree must not be locked or have
uncommitted changes; pass `--force` to override.

```
gh wt move [-f] <worktree> <new-path>
```

| Flag             | Description                                       |
| ---------------- | ------------------------------------------------- |
| `-f`, `--force`  | Move even when the worktree is dirty or locked.   |

**Examples**

```bash
gh wt move ../old-spot ../new-spot
gh wt move -f ../dirty-wt ../moved
```

---

### `gh wt prune`

**Aliases:** `gc`

Remove admin files in `$GIT_DIR/worktrees` for any worktrees whose working
directory no longer exists.

```
gh wt prune [flags]
```

| Flag                | Description                                                          |
| ------------------- | -------------------------------------------------------------------- |
| `-n`, `--dry-run`   | Show what would be pruned without removing anything.                 |
| `-v`, `--verbose`   | Report each removed entry.                                           |
| `--expire <time>`   | Only prune entries older than the given time (e.g. `30.days.ago`).   |

**Examples**

```bash
gh wt prune --dry-run -v
gh wt prune --expire 30.days.ago
```

---

### `gh wt remove`

**Aliases:** `rm`

Remove the working tree at `<worktree>`. The worktree must be clean (no
modifications and no untracked files) and unlocked; pass `--force` to override.

```
gh wt remove [-f] <worktree>
```

| Flag             | Description                                          |
| ---------------- | ---------------------------------------------------- |
| `-f`, `--force`  | Remove even when the worktree is dirty or locked.    |

**Examples**

```bash
gh wt remove ../old-feature
gh wt rm -f ../dirty-wt
```

> **Roadmap:** before removing, query GitHub for the worktree's branch and warn
> (with confirmation prompt) when there is an open PR or unpushed commits ahead
> of the remote.

---

### `gh wt repair`

**Aliases:** `fix`

Repair the back-pointers between the main repository and its linked worktrees
after either side has been moved on disk.

```
gh wt repair [<path>...]
```

Run with no arguments from inside the main repo to repair every linked
worktree, or pass explicit paths to repair specific ones.

**Examples**

```bash
gh wt repair
gh wt repair ../feature-a ../feature-b
```

---

### `gh wt unlock`

**Aliases:** `ul`, `unlk`

Unlock a previously locked worktree, allowing it to be pruned, moved, or
removed again.

```
gh wt unlock <worktree>
```

**Examples**

```bash
gh wt unlock ../release-1.x
```

---

## GitHub-aware roadmap

Layered on top of the plain passthrough; future items are tracked as
`TODO(gh-feature)` markers in the source:

- **Shipped:** `gh wt add --pr <number>` — fetch a PR's head ref and create a worktree on it (works for forks).
- **`gh wt add --issue <number>`** — create a branch named after an issue.
- **`gh wt list` PR annotations** — show PR number, state, and CI status next to each worktree.
- **`gh wt remove` safety checks** — warn when removing a worktree whose branch has an open PR or unpushed commits.
- **`gh wt clean`** (new command) — bulk-remove worktrees whose PRs are merged or closed.
- **`gh wt add --pr` polish** — safer non-force fetch by default; smarter remote selection for fork-heavy workflows.

## Project layout

```
.
├── main.go                  # tiny entry point
├── cmd/                     # cobra command tree (one file per subcommand)
│   ├── root.go
│   ├── add.go  list.go  lock.go  move.go
│   └── prune.go  remove.go  repair.go  unlock.go
└── internal/
    ├── gitx/                # thin `git` exec wrapper (errors carry exit codes)
    │   └── gitx.go
    └── ghpr/                # GitHub PR metadata via go-gh
        └── ghpr.go
```

## Contributing

1. Pick a `TODO(gh-feature)` from the source or the roadmap above.
2. `go build -o gh-wt .` and exercise it with `./gh-wt <sub> ...`.
3. Open a PR.

## License

[MIT](./LICENSE) © 2026 Vaibhav Jain
