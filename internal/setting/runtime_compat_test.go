package setting

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCubeRuntimeEnvAliases(t *testing.T) {
	const suffix = "TEST_CUBE_RUNTIME_COMPAT"
	for _, prefix := range []string{"CUBE_", "SAN_", "CLAUDE_"} {
		key := prefix + suffix
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct{ prefix, value string }{{"CLAUDE_", "claude"}, {"SAN_", "san"}, {"CUBE_", "cube"}, {"CUBE_", ""}} {
		t.Setenv(tc.prefix+suffix, tc.value)
		if got := Getenv(suffix); got != tc.value {
			t.Fatalf("after setting %s: got %q, want %q", tc.prefix, got, tc.value)
		}
	}
	want := []string{"CUBE_PROJECT_DIR=workspace", "SAN_PROJECT_DIR=workspace", "CLAUDE_PROJECT_DIR=workspace"}
	if got := EnvPair("PROJECT_DIR", "workspace"); !slices.Equal(got, want) {
		t.Fatalf("EnvPair = %v, want %v", got, want)
	}
}

func TestCubeAndLegacyConfigPathsAreSensitive(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{".cube", ".san"} {
		if got := isSensitivePath(filepath.Join(root, name, "settings.json")); got == "" {
			t.Errorf("%s settings not protected", name)
		}
	}
}
