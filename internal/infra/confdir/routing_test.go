package confdir

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCubeDirRouting(t *testing.T) {
	root := t.TempDir()
	cube, legacy := filepath.Join(root, ".cube"), filepath.Join(root, ".san")
	check := func(want string) {
		t.Helper()
		if got := Dir(root); got != want {
			t.Fatalf("Dir = %q, want %q", got, want)
		}
	}
	check(cube)
	for _, path := range []string{legacy, cube} {
		if err := os.Mkdir(path, 0o755); err != nil {
			t.Fatal(err)
		}
		check(path)
	}
}
