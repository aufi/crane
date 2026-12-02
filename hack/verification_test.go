package hack

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, contents string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), mode); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, dir string, env []string, name string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func TestUnitPackages(t *testing.T) {
	script, err := filepath.Abs("unit-packages.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, packages, want string
		status               string
		wantError            bool
	}{
		{
			name: "exclude only live suite subtree",
			packages: "example/crane/cmd/export\nexample/crane/e2e-tests/config\n" +
				"example/crane/e2e-tests/framework\nexample/crane/e2e-tests/utils\n" +
				"example/crane/e2e-tests/tests\nexample/crane/e2e-tests/tests/tier0\n" +
				"example/crane/e2e-tests/tests/tier1\nexample/crane/e2e-tests/tests/tier2\n" +
				"example/crane/e2e-tests/tests-extra\n",
			want: "example/crane/cmd/export\nexample/crane/e2e-tests/config\n" +
				"example/crane/e2e-tests/framework\nexample/crane/e2e-tests/utils\n" +
				"example/crane/e2e-tests/tests-extra\n",
		},
		{name: "discovery failure with partial output", packages: "example/crane/cmd/export\n", status: "17", wantError: true},
		{name: "empty discovery", wantError: true},
		{name: "only live suites", packages: "example/crane/e2e-tests/tests/tier2\n", wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			goBin := filepath.Join(dir, "custom go")
			status := tc.status
			if status == "" {
				status = "0"
			}
			writeFile(t, goBin, "#!/bin/bash\n[[ $* == 'list ./...' ]] || exit 99\nprintf '%s' '"+tc.packages+"'\nexit "+status+"\n", 0700)
			output, err := run(t, dir, []string{"GO=" + goBin}, "bash", script)
			if (err != nil) != tc.wantError {
				t.Fatalf("error = %v, output = %s", err, output)
			}
			if !tc.wantError && output != tc.want {
				t.Fatalf("got %q, want %q", output, tc.want)
			}
		})
	}
}

func TestMakeTestUnitStopsOnDiscoveryFailure(t *testing.T) {
	dir := t.TempDir()
	goBin := filepath.Join(dir, "custom go")
	marker := filepath.Join(dir, "test-ran")
	writeFile(t, goBin, `#!/bin/bash
case "$1" in
  list)
    printf '%s\n' example/crane/cmd/export
    echo 'intentional discovery failure' >&2
    exit 17
    ;;
  test)
    touch "$TEST_MARKER"
    ;;
esac
`, 0700)
	output, err := run(t, "..", []string{"TEST_MARKER=" + marker}, "make", "test-unit", "GO="+goBin)
	if err == nil || !strings.Contains(output, "intentional discovery failure") {
		t.Fatalf("expected discovery failure, got %v: %s", err, output)
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected make to stop before go test, marker stat: %v", err)
	}
}
