# AGENTS.md

Guidance for coding agents working in this repository.

## What this repo is

`github.com/hatus/cli-kit`: reusable Go packages for terminal applications on
macOS and Linux. A single module, no binaries. **Deprecated** in favor of
`github.com/hatus/go-libs`, and scheduled for removal: accept security fixes
only. Do not move or rewrite published tags. Removing the repository is the
maintainer's decision.

Documentation, code comments, commits and user-facing text are in Portuguese
(Brazilian); identifiers are English. Commit only when the user asks.

## Hard rules

- No new packages or features. Security fixes only.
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

release-please runs on every push to `main`; merging its release PR creates the
tag. A security fix is `fix:`, including the squash title. Never tag by hand nor
edit `CHANGELOG.md` or `.release-please-manifest.json`. Keep the
`// Deprecated:` notice in `go.mod`. A bad version gets a `retract` in `go.mod`
and a fix release.
