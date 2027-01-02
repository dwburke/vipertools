package vipertools

import (
	"errors"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestReadFile(t *testing.T) {
	for name, content := range map[string]string{
		"config.yml":  "section:\n  foo: bar\n",
		"config.json": `{"section": {"foo": "bar"}}`,
		"config.toml": "[section]\nfoo = \"bar\"\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(setup(t, map[string]string{name: content}), name)

			assertNoError(t, ReadFile(path))

			assertString(t, "section.foo", "bar")
			if got := viper.ConfigFileUsed(); got != path {
				t.Errorf("ConfigFileUsed() = %q, want %q", got, path)
			}
		})
	}
}

// ReadFile replaces previously loaded config rather than merging into it.
func TestReadFileReplacesConfig(t *testing.T) {
	dir := setup(t, map[string]string{"a.yml": "only_a: a\n", "b.yml": "only_b: b\n"})

	assertNoError(t, ReadFile(filepath.Join(dir, "a.yml")))
	assertNoError(t, ReadFile(filepath.Join(dir, "b.yml")))

	assertUnset(t, "only_a")
	assertString(t, "only_b", "b")
}

func TestReadFileEmptyName(t *testing.T) {
	setup(t, nil)

	if err := ReadFile(""); err == nil {
		t.Fatal("expected an error for an empty file name")
	}
}

func TestReadFileMissing(t *testing.T) {
	dir := setup(t, nil)

	if err := ReadFile(filepath.Join(dir, "missing.yml")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("error = %v, want fs.ErrNotExist", err)
	}
}

func TestReadFileInvalid(t *testing.T) {
	dir := setup(t, map[string]string{"bad.yml": invalidYAML})

	var parseErr viper.ConfigParseError
	if err := ReadFile(filepath.Join(dir, "bad.yml")); !errors.As(err, &parseErr) {
		t.Fatalf("error = %v, want ConfigParseError", err)
	}
}
