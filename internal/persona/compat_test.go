package persona

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCubePersonaDiscoveryAcrossConfigDirs(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	write := func(root, dir, name string) string {
		t.Helper()
		file := filepath.Join(root, dir, "personas", name, "system", "identity.md")
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(root+dir), 0o644); err != nil {
			t.Fatal(err)
		}
		return file
	}
	write(home, ".san", "legacy-only")
	write(home, ".cube", "shared")
	legacy := write(cwd, ".san", "shared")
	canonical := write(cwd, ".cube", "shared")
	r := NewRegistry(cwd)
	if _, ok := r.Get("legacy-only"); !ok {
		t.Error("legacy-only persona is missing")
	}
	if got, ok := r.Get("shared"); !ok || got.Scope != ScopeProject || got.Identity != cwd+".cube" {
		t.Fatalf("shared persona = %+v, want canonical project persona", got)
	}
	for _, file := range []string{legacy, canonical} {
		if !IsPersonaFile(cwd, file) {
			t.Errorf("edit not recognized: %s", file)
		}
	}
}
