# Version Management Guide

This document describes the version management approach for the Webull OpenAPI Go SDK.

---

## Version Control Locations

The Go SDK manages versions using the following methods:

| Location | File | Description |
|----------|------|-------------|
| Go Constant | `webull/version.go` | Version constant in code |
| Go Modules | `go.mod` | Go module version management |
| Git Tags | `v1.0.0` | Release tags |

---

## Version File Details

### webull/version.go

Version constant in Go code:

```go
package webull

const (
    // Version is the semantic version of the SDK.
    Version = "1.0.0"
)
```

### go.mod

Go Modules configuration:

```go
module github.com/webull-inc/webull-openapi-go-sdk

go 1.26.0
```

---

## Getting Version Information

```go
import "github.com/webull-inc/webull-openapi-go-sdk/webull"

func main() {
    fmt.Printf("SDK Version: %s\n", webull.Version)
}
```

---

## Releasing a New Version

### 1. Update Version Number

```bash
# Update webull/version.go
# Change Version = "1.1.0"
```

### 2. Update CHANGELOG

Add a changelog entry for the new version in `CHANGELOG.md`.

### 3. Create Git Tag

```bash
git add webull/version.go CHANGELOG.md
git commit -m "chore: release v1.1.0"
git tag v1.1.0
git push origin main --tags
```

---

## Semantic Versioning

Follows [Semantic Versioning 2.0.0](https://semver.org/):

- **MAJOR**: Incompatible API changes
- **MINOR**: Backward-compatible new features
- **PATCH**: Backward-compatible bug fixes

Examples:
- `1.0.0` - Initial stable release
- `1.1.0` - New feature added
- `1.1.1` - Bug fix
- `2.0.0` - Breaking changes

---

## Using a Specific Version

```bash
# Install a specific version
go get github.com/webull-inc/webull-openapi-go-sdk@v1.0.0

# Upgrade to the latest version
go get github.com/webull-inc/webull-openapi-go-sdk@latest

# List all available versions
go list -m -versions github.com/webull-inc/webull-openapi-go-sdk
```

---

## Contact Support

For version-related issues, please:
- Submit a GitHub Issue
- Contact the Webull OpenAPI support team
