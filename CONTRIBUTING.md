# Contributing to Crane

Thank you for your interest in contributing to Crane! This guide will help you get started.

## Quick Start

1. Fork and clone the repository:
   ```bash
   git clone https://github.com/<your-username>/crane.git
   cd crane
   ```

2. Follow the [testing guide](docs/development/testing.md) for cluster-free
   checks and any applicable live E2E tests.
3. Submit a pull request.

## Prerequisites

- **Go** 1.25+ (see `go.mod` for exact version)
- **GNU Make and Bash** for the shared verification commands
- **kubectl** (for deploying output to clusters and for `crane validate` with live cluster mode)
- **Docker** (optional, for container-based testing)
- **k8sdeploy** and source/target Kubernetes contexts for live E2E testing

## Development Setup

For detailed guides on architecture, testing, and advanced development workflows, see the [Development Documentation](docs/development/README.md).

## Code Standards

### Go Conventions

- Follow standard Go idioms and [Effective Go](https://go.dev/doc/effective_go) practices
- Use `gofmt` for formatting
- Prefer explicit error messages with context — include the actual type received, the API resource being processed, and enough context to debug without re-running

### Error Handling

Error messages must be actionable:

```go
// Good — shows actual object type
fmt.Errorf("expected *unstructured.Unstructured but got %T", object)

// Bad — shows nil pointer
fmt.Errorf("expected *unstructured.Unstructured but got %T", u)
```

### Working with Kubernetes API Objects

- Use `*unstructured.Unstructured` for dynamic resources
- Always check type assertions and provide informative error messages
- Include the actual resource type and API resource name in errors

## Commit and PR title conventions

Use `type: description` for commit subjects, including `/fs-fix` follow-ups.
See [AGENTS.md](AGENTS.md#pull-requests) for the `/fs-code` exception when
opening a new PR.

PR titles must start with an alias accepted by the title check. See the
[Konveyor versioning documentation](https://github.com/konveyor/release-tools/blob/main/VERSIONING.md)
for the full list. Common aliases include:

- `:bug:` for bug fixes, for example `:bug: Fix empty namespace handling`
- `:book:` for documentation
- `:seedling:` for infrastructure and other changes
- `:test_tube:` for integration and E2E tests

The validator also accepts `:warning:`, `:sparkles:`, and `:ghost:`.

## Pull Request Guidelines

**Title:** Clear and concise (under 70 characters)

**Body must include:**
- **Summary** — what changed and why
- **Impact** — severity, affected components
- **Test plan** - exact commands run and whether focused live E2E execution ran

**Before submitting:**

- [ ] The [cluster-free checks](docs/development/testing.md#cluster-free-checks) pass
- [ ] Changed Go files are formatted with `gofmt`
- [ ] Error messages are informative
- [ ] No unnecessary refactoring in the same PR
- [ ] Backward compatible (or documented breaking change)

## Testing

- All new features require tests
- Bug fixes should include regression tests when possible
- Use table-driven tests for multiple scenarios
- Test files: `*_test.go` in the same package
- Live E2E suites are under `e2e-tests/tests/`

See [Testing Guide](docs/development/testing.md) for detailed testing documentation.

## Reporting Issues

- Check existing issues before filing a new one
- Include reproduction steps, expected behavior, and actual behavior
- Include Crane version, Go version, and Kubernetes version

## Code of Conduct

Be respectful and constructive. We follow the [Konveyor community guidelines](https://www.konveyor.io/).
