package persona

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/genai-io/san/internal/infra/confdir"
)

// IsPersonaFile reports whether path points inside a user- or project-level
// persona directory under .cube or .san. Used to
// trigger a registry reload when a persona file is edited.
func IsPersonaFile(cwd, path string) bool {
	if path == "" {
		return false
	}
	// Cheap substring guard before paying for filepath.Abs/UserHomeDir.
	slash := "/" + filepath.ToSlash(path)
	if !strings.Contains(slash, "/"+confdir.Name+"/personas/") &&
		!strings.Contains(slash, "/"+confdir.LegacyName+"/personas/") {
		return false
	}
	return withinAny(path, scopeDirs(cwd))
}

func personasDir(root string) string { return filepath.Join(confdir.Dir(root), "personas") }

func personaRoots(root string) []string {
	return []string{filepath.Join(root, confdir.Name, "personas"), filepath.Join(root, confdir.LegacyName, "personas")}
}

func scopeDirs(cwd string) []string {
	var out []string
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		out = append(out, personaRoots(home)...)
	}
	if cwd != "" {
		out = append(out, personaRoots(cwd)...)
	}
	return out
}

func withinAny(path string, roots []string) bool {
	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	for _, dir := range roots {
		if isWithinDir(abs, dir) {
			return true
		}
	}
	return false
}

func isWithinDir(path, dir string) bool {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(absDir, path)
	if err != nil || rel == "." || filepath.IsAbs(rel) {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
