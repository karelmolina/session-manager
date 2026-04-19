# Agent Instructions

## Project Overview
TUI application for managing opencode sessions (review and bulk delete).

## Current State
- Repository initialized, no commits yet
- Only `README.md` exists
- Likely Go project (TUI suggests Bubbletea or similar)

## As Project Evolves

### Expected Structure
When code is added, update this file with:
- Exact build/test/lint commands from `Makefile`, `go.mod`, or CI configs
- Single test execution: `go test -run TestName ./path/to/package`
- Package boundaries and entrypoints
- Generated code locations (if any)
- Required environment variables or `.env` files
- Integration test prerequisites (services, fixtures)

### Convention Priorities
1. Executable sources (`Makefile`, `go.mod`, CI workflows) over prose
2. Lockfiles and manifests over documentation
3. Working code over comments

## Questions to Resolve
- Build system: `make`, `task`, or go-native?
- Testing: standard `go test`, or `testify`/`teatest` for TUI?
- CI/CD platform and required checks?
- Release process?
