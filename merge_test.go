package vipertools

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestMergeConfigs(t *testing.T) {
	dir := setup(t, map[string]string{
		"a.yml":  "shared: a\nonly_a: 1\nnested:\n  x: a\n  y: a\n",
		"b.json": `{"shared": "b", "only_b": 2, "nested": {"y": "b"}}`,
	})

	assertNoError(t, MergeConfigs([]string{
		filepath.Join(dir, "a.yml"),
		filepath.Join(dir, "b.json"),
	}))

	assertString(t, "shared", "b")
	assertString(t, "only_a", "1")
	assertString(t, "only_b", "2")
	assertString(t, "nested.x", "a")
	assertString(t, "nested.y", "b")
}

func TestMergeConfigsUsesSliceOrder(t *testing.T) {
	dir := setup(t, map[string]string{"a.yml": "shared: a\n", "b.yml": "shared: b\n"})

	assertNoError(t, MergeConfigs([]string{
		filepath.Join(dir, "b.yml"),
		filepath.Join(dir, "a.yml"),
	}))

	assertString(t, "shared", "a")
}

func TestMergeConfigsSkipsMissingFiles(t *testing.T) {
	dir := setup(t, map[string]string{"a.yml": "foo: a\n"})

	assertNoError(t, MergeConfigs([]string{
		filepath.Join(dir, "missing.yml"),
		filepath.Join(dir, "a.yml"),
	}))

	assertString(t, "foo", "a")
}

func TestMergeConfigsNoFiles(t *testing.T) {
	setup(t, nil)
	viper.Set("existing", "kept")

	assertNoError(t, MergeConfigs(nil))

	assertString(t, "existing", "kept")
}

func TestMergeConfigsStopsAtInvalidFile(t *testing.T) {
	dir := setup(t, map[string]string{
		"a.yml":   "from_a: yes\n",
		"bad.yml": invalidYAML,
		"c.yml":   "from_c: yes\n",
	})

	err := MergeConfigs([]string{
		filepath.Join(dir, "a.yml"),
		filepath.Join(dir, "bad.yml"),
		filepath.Join(dir, "c.yml"),
	})

	var parseErr viper.ConfigParseError
	if !errors.As(err, &parseErr) {
		t.Fatalf("error = %v, want ConfigParseError", err)
	}
	if !viper.IsSet("from_a") {
		t.Error("file before the invalid one was not merged")
	}
	assertUnset(t, "from_c")
}

func TestMergeConfigsUnsupportedExtension(t *testing.T) {
	dir := setup(t, map[string]string{"a.unknown": "foo: a\n"})

	err := MergeConfigs([]string{filepath.Join(dir, "a.unknown")})

	var unsupported viper.UnsupportedConfigError
	if !errors.As(err, &unsupported) {
		t.Fatalf("error = %v, want UnsupportedConfigError", err)
	}
}
