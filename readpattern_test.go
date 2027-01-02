package vipertools

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestReadPatternMergesOnlyMatches(t *testing.T) {
	dir := setup(t, map[string]string{
		"20.yml":     "shared: second\n",
		"10.yml":     "shared: first\nonly_first: x\n",
		"other.json": `{"from_json": true}`,
		"README":     "not a config file",
	})

	assertNoError(t, ReadPattern(filepath.Join(dir, "*.yml")))

	assertString(t, "shared", "second")
	assertString(t, "only_first", "x")
	assertUnset(t, "from_json")
}

func TestReadPatternLiteralPath(t *testing.T) {
	dir := setup(t, map[string]string{"a.yml": "foo: a\n"})

	assertNoError(t, ReadPattern(filepath.Join(dir, "a.yml")))

	assertString(t, "foo", "a")
}

func TestReadPatternNoMatches(t *testing.T) {
	dir := setup(t, nil)

	assertNoError(t, ReadPattern(filepath.Join(dir, "*.yml")))
}

func TestReadPatternMalformed(t *testing.T) {
	setup(t, nil)

	if err := ReadPattern("["); !errors.Is(err, filepath.ErrBadPattern) {
		t.Fatalf("error = %v, want ErrBadPattern", err)
	}
}

func TestReadPatternInvalidFile(t *testing.T) {
	dir := setup(t, map[string]string{"bad.yml": invalidYAML})

	var parseErr viper.ConfigParseError
	if err := ReadPattern(filepath.Join(dir, "*.yml")); !errors.As(err, &parseErr) {
		t.Fatalf("error = %v, want ConfigParseError", err)
	}
}

// Unlike ReadDir, ReadPattern ignores links whose target is missing.
func TestReadPatternSkipsDanglingSymlink(t *testing.T) {
	dir := setup(t, map[string]string{"b.yml": "foo: b\n"})
	danglingSymlink(t, dir, "a.yml")

	assertNoError(t, ReadPattern(filepath.Join(dir, "*.yml")))

	assertString(t, "foo", "b")
}
