# Contributing to Session Manager

Thanks for your interest! This project welcomes contributions.

## Quick Start

1. Fork the repository
2. Clone your fork: `git clone https://github.com/YOUR_USERNAME/session-manager.git`
3. Install Go 1.23+
4. Run tests: `go test ./...`

## Development Workflow

1. **Check existing issues** before starting work
2. **Open an issue** for bugs or feature requests
3. **Reference the issue** in your PR description

## Code Standards

- `go fmt` your code
- `go vet ./...` must pass
- `go test ./...` must pass
- Table-driven tests for multiple cases
- Golden files for TUI view output

## Pull Request Process

1. Branch from `main`: `git checkout -b feature/your-feature`
2. Make changes, add tests
3. Ensure all tests pass
4. Push and open PR referencing the issue

## Reporting Bugs

Include:
- Go version (`go version`)
- Operating system
- Steps to reproduce
- Expected vs actual behavior

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
