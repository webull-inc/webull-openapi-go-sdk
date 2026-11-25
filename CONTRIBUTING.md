# Contributing to Webull OpenAPI Go SDK

Thank you for your interest in contributing to the Webull OpenAPI Go SDK! This document provides guidelines and instructions for contributing.

## Table of Contents

1. [Code of Conduct](#code-of-conduct)
2. [Getting Started](#getting-started)
3. [Development Workflow](#development-workflow)
4. [Coding Standards](#coding-standards)
5. [Testing Guidelines](#testing-guidelines)
6. [Pull Request Process](#pull-request-process)
7. [Release Process](#release-process)
8. [Security Issues](#security-issues)

## Code of Conduct

We are committed to fostering a welcoming and inclusive community. Please read and follow our [Code of Conduct](CODE_OF_CONDUCT.md).

## Getting Started

### Prerequisites

- Go 1.26 or later
- Git
- A GitHub account

### Setting Up Development Environment

1. Fork the repository on GitHub
2. Clone your fork locally:
   ```bash
   git clone https://github.com/<your-username>/webull-openapi-go-sdk.git
   cd webull-openapi-go-sdk
   ```
3. Add the upstream remote:
   ```bash
   git remote add upstream https://github.com/webull-inc/webull-openapi-go-sdk.git
   ```
4. Install dependencies:
   ```bash
   go mod download
   ```

### Building the SDK

```bash
go build ./...
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with race detector
go test ./... -race

# Run tests with coverage
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## Development Workflow

### 1. Create a Branch

Create a feature branch from `main`:

```bash
git checkout -b feature/your-feature-name
```

Branch naming conventions:
- `feature/*` - new features
- `fix/*` - bug fixes
- `docs/*` - documentation changes
- `test/*` - test improvements
- `refactor/*` - code refactoring
- `chore/*` - maintenance tasks

### 2. Make Changes

Follow the [Coding Standards](#coding-standards) and [Testing Guidelines](#testing-guidelines).

### 3. Commit Changes

Use descriptive commit messages following the [Conventional Commits](https://www.conventionalcommits.org/) specification:

```
<type>(<scope>): <description>

[optional body]

[optional footer(s)]
```

Examples:
```
feat(client): add support for SG/TH/AU regions
fix(sign): handle generateNonce RNG failures
docs(README): update installation instructions
test(client): add query parameter encoding tests
```

### 4. Update Documentation

Update relevant documentation including:
- README.md
- API documentation comments
- CHANGELOG.md (add an `## [Unreleased]` section above the latest release if there is none)

### 5. Run Tests and Linters

Before submitting a PR, run the same checks as CI:

```bash
gofmt -l .            # must print nothing
go vet ./...
go test -race ./...
golangci-lint run ./...
go mod tidy           # go.mod and go.sum must not change
```

CI also runs `gosec` and `govulncheck`.

## Coding Standards

### General Guidelines

1. **Go Standards**: Follow [Effective Go](https://golang.org/doc/effective_go)
2. **Formatting**: Use `gofmt` or `goimports`
3. **Naming**: Use clear, descriptive names. Avoid abbreviations
4. **Comments**: Document exported functions, types, and constants
5. **Error Handling**: Always handle errors; don't ignore them

### Project Structure

```
webull-openapi-go-sdk/
├── webull/          # Core client implementation
├── auth/            # Authentication
├── account/         # Account-related APIs
├── activity/        # Cash and transfer activity APIs
├── order/           # Order-related APIs
├── instrument/      # Instrument APIs
├── quotes/          # Market data APIs
├── streaming/       # MQTT real-time market data
├── events/          # gRPC / SSE trade events
├── proto/           # Protobuf definitions
└── samples/         # Runnable examples
```

### Code Style

- Use `goimports` for imports sorting
- Wrap long comments and argument lists so they stay readable (`gofmt` does not enforce a line length)
- Use `camelCase` for variable names, `PascalCase` for exported identifiers
- Use meaningful variable names, not single-letter names except in short loops
- Add comments for complex logic
- Keep functions small and focused (ideally < 50 lines)

### Error Types

Define custom error types when needed:

```go
type APIError struct {
    HTTPStatus int    `json:"-"`
    ErrorCode  string `json:"error_code"`
    Message    string `json:"message"`
}

func (e *APIError) Error() string {
    return fmt.Sprintf("webull: http %d, code=%s, message=%s", 
        e.HTTPStatus, e.ErrorCode, e.Message)
}
```

### Logging

Use structured logging:

```go
logger.Info("Request completed",
    "method", req.Method,
    "url", req.URL,
    "status", resp.StatusCode,
    "duration", time.Since(start))
```

## Testing Guidelines

### Unit Tests

1. **Test Coverage**: Aim for 80%+ coverage for new code
2. **Test Structure**: Use table-driven tests when possible
3. **Test Naming**: follow the Go convention `Test<Function>_<Scenario>`; describe the scenario in the subtest name (`t.Run`)
4. **Test Data**: Place test data in a `testdata/` directory next to the test (create it when needed)
5. **Mocking**: Use `httptest` for HTTP responses

Example:

```go
func TestClient_QueryEncoding(t *testing.T) {
    tests := []struct {
        name     string
        query    map[string]string
        contains string
    }{
        {
            name:     "simple params",
            query:    map[string]string{"symbol": "AAPL"},
            contains: "symbol=AAPL",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // test implementation
        })
    }
}
```

### Integration Tests

1. **Tagging**: Use `//go:build integration` for integration tests
2. **Environment**: Use environment variables for credentials
3. **Cleanup**: Clean up resources after tests
4. **Rate Limiting**: Respect API rate limits

## Pull Request Process

### Before Submitting

1. Ensure your branch is up-to-date with `main`:
   ```bash
   git fetch upstream
   git rebase upstream/main
   ```
2. Run all tests and linters
3. Update CHANGELOG.md if applicable

### PR Description Template

```markdown
## Summary
Brief description of the changes

## Related Issues
Closes #123
Fixes #456

## Changes Made
- [ ] Change 1
- [ ] Change 2
- [ ] Change 3

## Testing
- [ ] Unit tests added/updated
- [ ] Integration tests run
- [ ] Manual testing performed

## Screenshots/Logs
If applicable

## Checklist
- [ ] Code follows project standards
- [ ] Documentation updated
- [ ] Tests added/updated
- [ ] CHANGELOG.md updated
- [ ] No breaking changes
```

### PR Review Process

1. **Automated Checks**: GitHub Actions will run tests and linters
2. **Code Review**: At least one maintainer must approve
3. **Changes Requested**: Address all review comments
4. **Merge**: Squash and merge with descriptive commit message

## Release Process

### Versioning

We follow [Semantic Versioning](https://semver.org/):
- **MAJOR**: Incompatible API changes
- **MINOR**: Backwards-compatible functionality additions
- **PATCH**: Backwards-compatible bug fixes

### Release Checklist

1. Update version in relevant files
2. Update CHANGELOG.md
3. Run full test suite
4. Create Git tag
5. Publish release on GitHub
6. Update documentation

## Security Issues

**Do not report security vulnerabilities in public issues.**

Please report security issues to security@webull.com with:
- Description of the vulnerability
- Steps to reproduce
- Potential impact
- Suggested fix (if any)

We will respond within 48 hours and work with you to resolve the issue.

## Need Help?

- Check existing issues and PRs
- Open a discussion on GitHub

Thank you for contributing to the Webull OpenAPI Go SDK! 🎉