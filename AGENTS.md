# AGENTS.md

## Skills

Load the caveman skill before doing any work:

```
skill: caveman
```

---

## What this repo is

`spm` (Skills Package Manager) — a Go CLI package manager for AI agent skills. It reads `spm.json`, resolves skill packages (GitHub releases or local dirs), installs them into `.agents/skills/<name>/`, and maintains `spm.lock.json`.

Module: `github.com/cstavro/spm`  
Go version: 1.26.2 (set in `go.mod`; installed manually in devcontainer)

---

## Developer commands

```sh
make build        # build binary (go build -o spm .)
make test         # run tests (go test ./...)
make fmt          # check formatting (gofmt -l .)
make vet          # static analysis (go vet ./...)
make all          # fmt + vet + build
go run . <subcommand>     # run from source
```

A `Makefile` exists with `build`, `test`, `fmt`, `vet`, and `all` targets. No Taskfile, CI workflows, linter config, or codegen steps exist.

---

## Package structure

```
main.go                  # calls cmd.Execute()
cmd/                     # Cobra subcommands: root, add, install, list, remove, update
internal/config/         # Load/Save spm.json and spm.lock.json
internal/resolver/       # dispatch.go picks GitHub or local resolver
internal/installer/      # Install()/Uninstall() — writes to .agents/skills/
```

---

## CLI behavior quirks

- `spm add <source> [name]` — skill name defaults to the **last path segment** of source; pass explicit name to override.
- `spm update` with no args updates **all** skills; pass a name to restrict.
- `spm install` skips re-download if lock commit matches and all files are present on disk.
- `spm update` ignores the lock and forces re-resolution.

---

## Source format

| Scheme | Example |
|--------|---------|
| GitHub | `github:owner/repo/subdir[@version]` |
| Local  | `./path`, `../path`, `/abs/path`, `~/path` |

Version is parsed as the last `@`-delimited segment that contains no `/`.  
Without a version, GitHub resolver tries: latest release → latest git tag → `HEAD`.

---

## GitHub auth

Reads `GITHUB_TOKEN` env var first; falls back to `gh auth token`. Public repos work unauthenticated but may hit rate limits.

---

## Lock file

- `spm.lock.json` stores `commit` (SHA) for GitHub sources and `content_hash` (SHA-256) for local sources.
- Both `spm.json` and `spm.lock.json` should be committed.
- Install is optimistically skipped when commit/hash matches and files exist.

---

## Installation target

Skills are always written to `.agents/skills/<name>/` relative to cwd. The directory is fully removed before each install (clean reinstall).

---

## No tests yet

No `*_test.go` files exist anywhere. `go test ./...` will pass vacuously.
