package system

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCubeLegacyInstructionsKeepAgentsChain(t *testing.T) {
	home, root := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	sub := filepath.Join(root, "child")
	global := filepath.Join(home, ".san", "SAN.md")
	primary := filepath.Join(root, "AGENTS.md")
	legacy := filepath.Join(sub, ".cube", "CUBE.md")
	local := filepath.Join(root, ".cube", "CUBE.local.md")
	for _, path := range []string{filepath.Join(root, ".git"), global, primary, filepath.Join(root, ".cube", "CUBE.md"), legacy, filepath.Join(sub, "SAN.md"), local} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("fixture"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var got []string
	for _, f := range LoadMemoryFiles(sub) {
		got = append(got, f.Path)
	}
	if want := []string{global, primary, legacy, local}; !slices.Equal(got, want) {
		t.Fatalf("instruction paths = %v, want %v", got, want)
	}
}
