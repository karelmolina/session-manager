# Agent Instructions

## Project Overview
TUI application for managing opencode sessions (review and bulk delete).

## Build & Test

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run single test
go test -run TestName ./path/to/package

# Build
go build ./...

# Format
gofmt -w .

# Vet
go vet ./...
```

## Architecture

| Package | Purpose |
|---------|---------|
| `internal/store` | SQLite database abstraction (`SessionStore` interface) |
| `internal/tui` | Bubbletea TUI (model, update, view) |
| `main.go` | CLI entrypoint (`--db-path` flag) |

## Key Conventions

- **Executable sources over prose** — trust `Makefile`, `go.mod`, CI over docs
- **Table-driven tests** for multiple cases
- **Golden files** for view output (`testdata/*.golden`)
- **Mock store** for TUI tests (inject `SessionStore` interface)
- **No linter yet** — rely on `go vet` + `gofmt`

## Entrypoints

- `go run .` — launch TUI with default DB path
- `go run . --db-path /custom/path.db` — custom database

## Testing Quirks

- Store tests use `:memory:` SQLite
- TUI tests use `teatest.NewTestModel` for interactive flows
- View tests compare against golden files; update with `-update` flag

## Dependencies

- `github.com/charmbracelet/bubbletea` — TUI framework
- `github.com/charmbracelet/lipgloss` — styling
- `modernc.org/sqlite` — pure-Go SQLite driver

## Questions to Resolve
- Add linter (golangci-lint)?
- CI/CD platform and required checks?
- Release process (goreleaser)?
