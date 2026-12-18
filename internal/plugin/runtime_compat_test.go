package plugin

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCubeManifestPrecedence(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct{ dir, name string }{{".claude-plugin", "claude"}, {".san-plugin", "san"}, {".cube-plugin", "cube"}} {
		dir := filepath.Join(root, tc.dir)
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "plugin.json"), []byte(`{"name":"`+tc.name+`"}`), 0o644); err != nil {
			t.Fatal(err)
		}
		manifest, err := loadManifest(root)
		if err != nil || manifest.Name != tc.name {
			t.Fatalf("after adding %s: manifest = %+v, err = %v", tc.dir, manifest, err)
		}
	}
	if got := ExpandPluginRoot("${CUBE_PLUGIN_ROOT}:${SAN_PLUGIN_ROOT}:${CLAUDE_PLUGIN_ROOT}", "plugin"); got != "plugin:plugin:plugin" {
		t.Errorf("plugin root aliases expanded to %q", got)
	}
}
