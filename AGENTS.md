# seckey-gen Development Guide

This document defines the development practices every agent and developer working in this project must
follow.

## Project Overview

- **Language**: Go (1.24+)
- **Purpose**: CLI utility that generates cryptographically secure API keys/secret keys
- **Build tool**: Taskfile (`task`)
- **Package manager**: ppm (`ppm.json`)

## Development Principles

- **Security first**: Randomness must come from `crypto/rand`. Never use `math/rand`.
- **Keep the distribution uniform**: Use rejection sampling when mapping onto the character set to remove bias.
- **Concise code**: No verbose comments, agent monologue, or unnecessary explanation. Write comments only to explain "why".

## TDD Approach

- For major feature additions/changes, **write the test first**, then implement.
- Tests live in `cmd/root_test.go` in table-driven style.
- Tests must run fast and independently. Do not depend on the network or external state.
- Verify uniformity of randomness logic with a statistical test (chi-square, etc.).

## Commands

```bash
task fmt     # go fmt ./...
task test    # go test -v ./...
task build   # go build -o seckey-gen main.go
task clean   # remove build artifacts
task         # run clean + fmt + test + build
```

## Commit Rules

- Write concise commit messages with an English Conventional Commits prefix plus a Korean summary (e.g. `feat(cli): ...`).
- Do not commit build artifacts (`seckey-gen`, `scgen`). They are in `.gitignore`.
- Never commit secret keys, tokens, or personal data.

## Release

- Pushing a tag (`v*`) makes GitHub Actions build platform-specific binaries and create a ppm release.
- Release assets follow the `{bin_name}_{os}_{arch}.tar.gz` + `.sha256` format.
