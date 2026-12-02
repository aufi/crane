# Testing Guide

## Cluster-free checks

Run these commands from the repository root:

```bash
# Build all packages and write ./crane
make build

# All cluster-free unit tests, including E2E helpers
make test-unit

# Compile every E2E suite without running tests or benchmarks
make test-e2e-compile

# Specific package
go test ./internal/transform/...

# Verbose output
go test -v ./internal/validate/...

# Unit coverage using the same settings as CI
make test-unit GO_TEST_ARGS=-v COVERAGE_PROFILE=coverage.out COVERAGE_MODE=atomic
go tool cover -html=coverage.out
```

`make test-unit` derives its package list from `go list ./...` and excludes
the live `e2e-tests/tests/` subtree. It includes `e2e-tests/config`,
`e2e-tests/framework`, `e2e-tests/utils`, and verification-tool tests in `hack/`.
A bare `go test ./...` also executes the live Ginkgo suites and can require
clusters and external tools.

Use `GO_TEST_ARGS` for flags such as `-v`, `-race`, or `-count=1`. Set `GO`
to select another Go executable. Set `COVERAGE_PROFILE` to enable coverage;
`COVERAGE_MODE` defaults to `atomic`.

The shared targets require GNU Make, Bash, and the Go version in `go.mod`.
They do not require a kubeconfig, live clusters, or `k8sdeploy`.

### Test Conventions

- Test files are `*_test.go` in the same package
- Use table-driven tests for multiple scenarios
- Test helpers go in `test_helpers.go` files (e.g., `internal/transform/test_helpers.go`)

### Table-Driven Test Example

```go
func TestValidateStageName(t *testing.T) {
    tests := []struct {
        name      string
        stageName string
        wantErr   bool
    }{
        {"valid plugin stage", "10_KubernetesPlugin", false},
        {"valid custom stage", "30_CustomEdits", false},
        {"missing number", "KubernetesPlugin", true},
        {"missing name", "10_", true},
        {"empty", "", true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := ValidateStageName(tt.stageName)
            if (err != nil) != tt.wantErr {
                t.Errorf("ValidateStageName(%q) error = %v, wantErr %v",
                    tt.stageName, err, tt.wantErr)
            }
        })
    }
}
```

### Testing with Temporary Directories

Many tests create temporary directories for export/transform/output:

```go
func TestSomething(t *testing.T) {
    tmpDir := t.TempDir() // Automatically cleaned up
    exportDir := filepath.Join(tmpDir, "export")
    os.MkdirAll(exportDir, 0700)
    // ... test logic
}
```

## E2E Tests

### Location

E2E tests live in `e2e-tests/`:

```text
e2e-tests/
├── framework/              # Test framework (app deployment, kubectl wrappers, pipeline)
├── tests/                  # Test cases (mtc_XXX_*.go)
├── golden-manifests/       # Expected output fixtures
└── utils/                  # Helper utilities
```

### Running E2E tests

From the repository root, install the Ginkgo CLI version declared in `go.mod`
and add its installation directory to the current shell's `PATH`:

```bash
GINKGO_VERSION="$(go list -m -f '{{.Version}}' github.com/onsi/ginkgo/v2)"
go install "github.com/onsi/ginkgo/v2/ginkgo@$GINKGO_VERSION"
GINKGO_BIN_DIR="$(go env GOBIN)"
if [ -z "$GINKGO_BIN_DIR" ]; then
  GINKGO_GOPATH="$(go env GOPATH)"
  GINKGO_BIN_DIR="${GINKGO_GOPATH%%:*}/bin"
fi
export PATH="$GINKGO_BIN_DIR:$PATH"
ginkgo version
```

Live E2E tests require running Kubernetes clusters, `kubectl`, `k8sdeploy`,
and the configured kubeconfig contexts. The default suite mode requires
non-admin contexts for namespace-admin scenarios. See the
[E2E guide](../../e2e-tests/README.md#running-the-tests) for full-suite and
tier runs, suite flags, and scenario-specific plugin and transfer settings.

### Run a focused Ginkgo spec

From the repository root, select the test file and derive the suite directory
from its path. `--fail-on-empty` fails if the filter selects no specs. Replace
`TEST_FILE`, the context names, and the binary paths for your scenario. This
example uses `src` and `tgt` for admin contexts and `src-dev` and `tgt-dev`
for non-admin contexts.

Use clusters containing only disposable test workloads. During cleanup this
example deletes the `mta-810-configmap` namespace on both source and target,
including any resources already present there. Before running it, verify that
the namespace does not exist on either cluster.

```bash
TEST_FILE=e2e-tests/tests/tier0/mta_810_configmap_test.go
TEST_SUITE="$(dirname "$TEST_FILE")"
test -f "$TEST_FILE" && ginkgo run -v --fail-on-empty --focus-file="$TEST_FILE" "$TEST_SUITE" -- \
  --k8sdeploy-bin=/path/to/k8sdeploy \
  --crane-bin="$PWD/crane" \
  --source-context=src \
  --target-context=tgt \
  --source-nonadmin-context=src-dev \
  --target-nonadmin-context=tgt-dev \
  --verbose-logs
```

Check the specific spec's result in the Ginkgo output. A skipped spec is not
live coverage, even when the command succeeds. See [Using the Crane E2E skill](crane-e2e-skill.md)
for how to request or review E2E work.

### Golden Manifests

The `golden-manifests/` directory contains expected export and output for known applications (e.g., `redis`, `simple-nginx-nopv`). E2E tests compare actual output against these fixtures.

### Writing E2E Tests

Follow existing patterns in `e2e-tests/tests/`:

1. Use `framework.DeployApp()` to set up the test application
2. Run the Crane pipeline using `framework.RunPipeline()`
3. Compare output against golden manifests or verify specific resource properties

## CI

- Build, unit tests with coverage, and E2E suite compilation use `make build`,
  `make test-unit`, and `make test-e2e-compile` in `.github/workflows/go.yml`.
- Live direct and indirect PR tests use `e2e-pr-tester.yaml` and
  `e2e-indirect-pr-tester.yaml`. Main-branch and nightly suites use
  `run-e2e-tier0-tests.yml` and `run-e2e-tier1-tests.yml`.

## Test Coverage

To check coverage for a specific package:

```bash
go test -coverprofile=cover.out ./internal/transform/
go tool cover -func=cover.out
```

Guidelines:
- All new features require tests
- Bug fixes should include regression tests
- Focus on testing behavior, not implementation details
