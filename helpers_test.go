package vipertools

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

const invalidYAML = "foo: [unclosed\n"

// setup isolates a test from viper's global state and writes the given files
// (name -> content) to a temp directory, whose path it returns.
// Tests using it must not run in parallel.
func setup(t *testing.T, files map[string]string) string {
	t.Helper()
	viper.Reset()
	t.Cleanup(viper.Reset)

	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// danglingSymlink creates a link in dir to a file that does not exist.
func danglingSymlink(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.Symlink(filepath.Join(dir, "no-such-target"), filepath.Join(dir, name)); err != nil {
		t.Skipf("cannot create symlink: %v", err)
	}
}

func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func assertString(t *testing.T, key, want string) {
	t.Helper()
	if got := viper.GetString(key); got != want {
		t.Errorf("viper key %q = %q, want %q", key, got, want)
	}
}

func assertUnset(t *testing.T, key string) {
	t.Helper()
	if viper.IsSet(key) {
		t.Errorf("viper key %q = %v, want unset", key, viper.Get(key))
	}
}
