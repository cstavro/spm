# Contributing to spm

Thank you for your interest in contributing.

## Requirements

- Go 1.26.2+
- [gh](https://cli.github.com/) (optional, used for GitHub auth fallback)

## Workflow

1. Fork the repository and clone your fork.
2. Create a feature branch: `git checkout -b my-feature`
3. Make your changes.
4. Run the full check suite before committing:
   ```sh
   make all   # fmt + vet + build
   make test  # run tests
   ```
5. Push your branch and open a pull request against `main`.

## Code Style

- All Go code must be formatted with `gofmt`. Run `make fmt` to auto-format, or `make lint` to check without modifying files.
- All exported symbols must have doc comments.
- Errors must be wrapped with context using `fmt.Errorf("...: %w", err)`.

## Tests

Run tests with:

```sh
make test
```

New behaviour should be covered by tests where practical. `go test ./...` must pass with no failures before submitting a PR.

## Reporting Issues

Open an issue on [GitHub](https://github.com/cstavro/spm/issues) with:
- `spm version` output
- OS and Go version
- Steps to reproduce
- Expected vs actual behaviour
