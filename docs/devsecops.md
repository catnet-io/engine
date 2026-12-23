# DevSecOps in the CatNet engine

The rules shared by every CatNet repository are in the
[organization guide](https://github.com/catnet-io/.github/blob/develop/CONTRIBUTING.md#engineering-standards).
This page describes how this repository applies them.

## Checks

| Workflow | When | What it does |
|---|---|---|
| `ci.yml` | push and pull request | module integrity, pinned actions, formatting, `go vet`, build, tests with the race detector, minimum coverage |
| `golangci-lint.yml` | push and pull request | static checks, including `gosec` |
| `codeql.yml` | push, pull request, weekly | security analysis of the code |
| `govulncheck.yml` | push, pull request, weekly | known vulnerabilities in dependencies and the standard library |
| `semver.yml` | pull request and release tag | reports Go API changes; refuses a tag whose version does not match them |
| `pr-rules-enforcer.yml` | pull request to `main` | source branch and signed commits |

Dependabot proposes updates to GitHub Actions and Go modules every week.

## Rules specific to the engine

- Add no external dependency without a strong reason. The engine uses only the standard library.
- Parsing of targets and network responses must never panic on malformed input. Cover it with a
  fuzz test, and run it with `go test -fuzz=FuzzParseRange -fuzztime=30s ./pkg/targets`.
- Keep the sanitization of exported data in `pkg/exporter`.
- Keep scan data out of logs.

## Before opening a pull request

```bash
gofmt -l .
go vet ./...
go test -race ./...
```

## Releasing

1. Move the `[Unreleased]` changelog entries to the new version and merge to `main`.
2. Check the API report of the last pull request to choose a minor or a patch version.
3. Run `./scripts/verify-release-tag.sh vX.Y.Z` on the local tag before pushing it. The Go module
   proxy keeps a pushed version forever.
