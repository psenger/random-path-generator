# Contributing

We welcome contributions to Random Path Generator.

## Getting Started

```bash
git clone https://github.com/user/random-path-generator.git
cd random-path-generator
go mod download
```

## Development Workflow

1. Create a feature branch from `main`
2. Make your changes
3. Run the test suite
4. Submit a pull request

```bash
git checkout -b feature/your-feature-name

# Make changes...

go test ./...
go build

# Submit PR
```

## Running Tests

```bash
# Run all tests
go test -v ./...

# With coverage
go test -cover ./...

# Benchmarks
go test -bench=. ./...
```

## Code Guidelines

- Follow standard Go conventions (`go fmt`, `go vet`)
- Add tests for new functionality
- Update documentation for user-facing changes
- Keep commits focused and atomic

## Adding New Tiles

1. Create a new `.md` file in the `tiles/` directory
2. Follow the [Tile Format](README.md#tile-format) specification
3. Ensure ENTRY is at `x=0` and EXIT is at `x=size.x-1`
4. Test that paths generate correctly with your tile included

## Reporting Issues

- Check existing issues before creating a new one
- Include reproduction steps and expected vs actual behavior
- For bugs, include Go version and OS

## Pull Request Process

1. Ensure all tests pass
2. Update README.md if adding user-facing features
3. Keep PRs focused on a single change
4. Respond to review feedback promptly