# Contributing to go-postgres-types

Thank you for your interest in contributing to go-postgres-types! This document provides guidelines and instructions for contributing.

## Code of Conduct

By participating in this project, you agree to abide by our Code of Conduct: be respectful, inclusive, and constructive.

## How to Contribute

### Reporting Bugs

If you find a bug, please create an issue with:
- A clear, descriptive title
- Steps to reproduce the issue
- Expected behavior
- Actual behavior
- Go version and OS
- Any relevant code snippets or logs

### Suggesting Enhancements

We welcome enhancement suggestions! Please create an issue with:
- A clear, descriptive title
- Detailed explanation of the proposed feature
- Use cases and benefits
- Possible implementation approach (if you have ideas)

### Pull Requests

1. **Fork the repository** and create your branch from `main`

2. **Make your changes**
   - Write clear, readable code
   - Follow Go conventions and best practices
   - Add tests for new functionality
   - Update documentation as needed

3. **Ensure tests pass**
   ```bash
   go test -v -race ./...
   ```

4. **Check code quality**
   ```bash
   # Format code
   gofmt -s -w .

   # Run go vet
   go vet ./...

   # Run linter (if you have golangci-lint installed)
   golangci-lint run
   ```

5. **Update documentation**
   - Update README.md if you add features
   - Add examples if applicable
   - Update CHANGELOG.md following [Keep a Changelog](https://keepachangelog.com/)

6. **Commit your changes**
   - Use clear, descriptive commit messages
   - Follow conventional commits format:
     ```
     feat: add StringArray type
     fix: handle nil values in Scan()
     docs: update README with new examples
     test: add tests for edge cases
     ```

7. **Push to your fork** and create a Pull Request

## Development Setup

```bash
# Clone your fork
git clone https://github.com/YOUR_USERNAME/go-postgres-types.git
cd go-postgres-types

# Install dependencies
go mod download

# Run tests
go test -v ./...

# Run tests with coverage
go test -v -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run benchmarks
go test -bench=. -benchmem ./...
```

## Code Style

- Follow standard Go formatting (use `gofmt` or `goimports`)
- Write clear, self-documenting code
- Add comments for exported types and functions
- Keep functions focused and concise
- Use meaningful variable names

## Testing

- Write tests for all new functionality
- Aim for high test coverage (target: >90%)
- Include edge cases and error conditions
- Use table-driven tests where appropriate
- Add benchmarks for performance-critical code

Example test structure:
```go
func TestFeature(t *testing.T) {
    tests := []struct {
        name        string
        input       interface{}
        expected    Type
        expectError bool
    }{
        {
            name:     "description",
            input:    value,
            expected: expectedValue,
        },
        // more test cases...
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // test implementation
        })
    }
}
```

## Adding New Types

When adding a new PostgreSQL type (e.g., StringArray, IntArray):

1. Create the type in `postgres/` directory
2. Implement `sql.Scanner` interface
3. Implement `driver.Valuer` interface
4. Add helper methods (ToSlice, FromSlice, Contains, etc.)
5. Write comprehensive tests (including benchmarks)
6. Add examples to `examples/` directory
7. Update README.md with usage instructions

## Documentation

- Add GoDoc comments for all exported types and functions
- Include usage examples in comments
- Update README.md with new features
- Add practical examples to `examples/` directory

## Questions?

Feel free to:
- Open an issue for questions
- Start a discussion in GitHub Discussions
- Reach out to maintainers

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

---

Thank you for contributing to go-postgres-types! 🎉
