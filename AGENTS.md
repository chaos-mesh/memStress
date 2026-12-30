# Repository Guidelines

## Project Structure & Module Organization

memStress is a Linux command-line tool that simulates memory allocation. The root package contains `main.go` for flag parsing, worker subprocesses, and memory allocation, and `main_test.go` for unit tests. The `Makefile` defines build and packaging targets. GitHub Actions workflows live in `.github/workflows/`.

## Build, Test, and Development Commands

- `make help` lists available targets.
- `make build` uses Docker to build a static Linux executable at `./memStress` for the image's architecture. Keep the Makefile's `GO_VERSION` aligned with `go.mod`.
- `make vet` runs `go vet ./...` in the same container.
- `make release VERSION=vX.Y.Z` packages Linux amd64 and arm64 binaries into separate tarballs under `dist/`.
- On Linux, `PATH="$PWD:$PATH" ./memStress -size 16MiB -time 1s -workers 2` ramps up to 16 MiB total across two workers. The parent finds worker binaries on `PATH`. Press Ctrl+C to stop it after the ramp.

Reuse existing Go build and module caches and existing Docker image and build caches when available. Avoid creating per-task caches.

## Coding Style & Naming Conventions

Format Go changes with `gofmt` and use its standard indentation. Keep standard-library and third-party imports in separate groups. Follow existing Go naming conventions, such as `linearGrow` for an unexported function, and retain Apache 2.0 headers in Go source files.

## Testing Guidelines

Use Go's standard `testing` package. Put tests in `*_test.go` files and name them `Test<Behavior>`, following `TestLinearGrowSubMillisecond`. Run `go test ./...` on Linux. Add targeted regression tests for allocation or worker changes. CI runs `make vet` and `make build` with the Go toolchain installed on the runner.

## Commits, Pull Requests, and Changelog

Summarize the main change in a short imperative commit subject with a prefix such as `fix:`, `fix(workers):`, or `chore:`. Omit the body unless the reason needs explanation. Sign off every commit with `git commit -s`.

In PR descriptions, briefly explain the problem and what changed. Link related issues when available and summarize the checks you ran. Leave debugging history, local test details, commands, and logs out of the PR.

Keep changelog entries short. Focus on user-visible changes and essential compatibility or upgrade notes. For changes merged via PRs, end each entry with Markdown links to all relevant PRs.
