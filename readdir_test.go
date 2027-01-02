package vipertools

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestReadDirMergesInNameOrder(t *testing.T) {
	dir := setup(t, map[string]string{
		"20.json": `{"shared": "second", "only_second": "y"}`,
		"10.yml":  "shared: first\nonly_first: x\n",
	})

	assertNoError(t, ReadDir(dir))

	assertString(t, "shared", "second")
	assertString(t, "only_first", "x")
	assertString(t, "only_second", "y")
}

func TestReadDirTrailingSlash(t *testing.T) {
	dir := setup(t, map[string]string{"a.yml": "foo: a\n"})

	assertNoError(t, ReadDir(dir+"/"))

	assertString(t, "foo", "a")
}

func TestReadDirEmpty(t *testing.T) {
	assertNoError(t, ReadDir(setup(t, nil)))
}

func TestReadDirMissing(t *testing.T) {
	dir := setup(t, nil)

	err := ReadDir(filepath.Join(dir, "missing"))

	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("error = %v, want fs.ErrNotExist", err)
	}
}

func TestReadDirInvalidFile(t *testing.T) {
	dir := setup(t, map[string]string{"bad.yml": invalidYAML})

	var parseErr viper.ConfigParseError
	if err := ReadDir(dir); !errors.As(err, &parseErr) {
		t.Fatalf("error = %v, want ConfigParseError", err)
	}
}

func TestReadDirNonConfigFile(t *testing.T) {
	dir := setup(t, map[string]string{"notes.unknown": "hello\n"})

	var unsupported viper.UnsupportedConfigError
	if err := ReadDir(dir); !errors.As(err, &unsupported) {
		t.Fatalf("error = %v, want UnsupportedConfigError", err)
	}
}

func TestReadDirFailsOnSubdirectory(t *testing.T) {
	dir := setup(t, nil)
	assertNoError(t, os.Mkdir(filepath.Join(dir, "sub"), 0o700))

	if err := ReadDir(dir); err == nil {
		t.Fatal("expected an error for a subdirectory")
	}
}

func TestReadDirFailsOnDanglingSymlink(t *testing.T) {
	dir := setup(t, nil)
	danglingSymlink(t, dir, "link.yml")

	if err := ReadDir(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("error = %v, want fs.ErrNotExist", err)
	}
}
