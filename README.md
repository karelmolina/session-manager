# Session Manager

[![Go Report Card](https://goreportcard.com/badge/github.com/karelmolina/session-manager)](https://goreportcard.com/report/github.com/karelmolina/session-manager)
[![Go Version](https://img.shields.io/badge/go-%3E%3D1.23-blue)](https://golang.org)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)

A terminal UI for managing [opencode](https://opencode.ai) sessions. Review past sessions, browse by project, and bulk delete when needed.

## Features

- **Project-grouped session list** — sessions organized by opencode project
- **Expandable tree view** — press `Enter` to expand/collapse project sessions
- **Keyboard navigation** — `j`/`k` or `↑`/`↓` to move, `q` to quit
- **Session metadata** — title, created date, message count at a glance
- **Zero configuration** — auto-discovers opencode database at `~/.local/share/opencode/opencode.db`

## Installation

```bash
go install github.com/karelmolina/session-manager@latest
```

Or clone and build:

```bash
git clone https://github.com/karelmolina/session-manager.git
cd session-manager
go build -o session-manager .
```

## Usage

```bash
# Launch with default database path
session-manager

# Specify custom database path
session-manager --db-path /path/to/opencode.db
```

### Key Bindings

| Key | Action |
|-----|--------|
| `↑` / `k` | Move up |
| `↓` / `j` | Move down |
| `Enter` | Expand/collapse project |
| `q` / `Ctrl+C` | Quit |

## Requirements

- Go 1.23+
- opencode SQLite database (auto-detected at `~/.local/share/opencode/opencode.db`)

## Development

```bash
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific test
go test -run TestName ./path/to/package

# Build
go build ./...

# Format code
gofmt -w .

# Vet
go vet ./...
```

## Architecture

- `internal/store` — SQLite database abstraction (`SessionStore` interface)
- `internal/tui` — Bubbletea TUI (model, update, view)
- `main.go` — CLI entrypoint

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT — see [LICENSE](LICENSE).
