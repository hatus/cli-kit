# AGENTS.md

Guidance for coding agents working in this repository.

## What this repo is

`github.com/hatus/cli-kit`: reusable Go packages for terminal applications on
macOS and Linux. A single module, no binaries. **Deprecated** in favor of
`github.com/hatus/go-libs` and **archived**: the repository is read-only and takes
no changes, security fixes included. Do not move or rewrite published tags.
Unarchiving is the maintainer's decision.

Documentation, code comments, commits and user-facing text are in Portuguese
(Brazilian); identifiers are English. Commit only when the user asks.

## Hard rules

- No new packages, features or fixes.
- The kit never imports an application and never reads an application's own
  environment variables; differences come in as parameters.
- No global state, no `init()` side effects. Do not start goroutines that a
  caller cannot stop.
- The exported API is a contract. Keep it small; every exported identifier has a
  doc comment. Do not break it without approval. Deprecate with `// Deprecated:`
  for at least one minor version.
- `go.mod` keeps the lowest Go version the dependencies allow (`go 1.26.0`), with
  no `replace`.

## Code conventions

`golangci-lint run` must pass; never silence a linter without
`//nolint:<linter> // <reason>`. Tests are table-driven where it helps and use
only the standard library.

## Commands

```bash
go mod tidy -diff
go vet ./...
golangci-lint run
go test -race ./...
go build ./...
```

## Release

There are no further releases. The `ci` and `release` workflows are disabled. Their
actions are referenced by mutable tags: if the repository is ever unarchived, pin
them by commit SHA before enabling any workflow.
