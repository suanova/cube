// Package env provides a single place to define environment variables that are
// exported to child processes (Bash tool, hooks, MCP servers, etc.).
//
// Cube variables are also emitted with the legacy SAN_ and Claude-compatible
// CLAUDE_ prefixes.
package setting

import (
	"os"
	"path/filepath"

	"github.com/genai-io/san/internal/infra/confdir"
)

const (
	prefix       = "CUBE_"
	legacyPrefix = "SAN_"
	aliasPrefix  = "CLAUDE_"
)

var aliasPrefixes = []string{legacyPrefix, aliasPrefix}

// EnvPair creates env entries for a single key=value, including aliases.
//
//	EnvPair("PROJECT_DIR", "/tmp") →
//	  ["CUBE_PROJECT_DIR=/tmp", "SAN_PROJECT_DIR=/tmp", "CLAUDE_PROJECT_DIR=/tmp"]
func EnvPair(key, value string) []string {
	out := make([]string, 0, 1+len(aliasPrefixes))
	out = append(out, prefix+key+"="+value)
	for _, a := range aliasPrefixes {
		out = append(out, a+key+"="+value)
	}
	return out
}

// EnvPairs creates env entries for multiple key=value pairs.
func EnvPairs(kvs ...string) []string {
	if len(kvs)%2 != 0 {
		panic("config.EnvPairs: odd number of arguments")
	}
	out := make([]string, 0, len(kvs)/2*(1+len(aliasPrefixes)))
	for i := 0; i < len(kvs); i += 2 {
		out = append(out, EnvPair(kvs[i], kvs[i+1])...)
	}
	return out
}

// RuntimeEnvMeta holds session and workspace metadata exported to child shell
// processes as CUBE_* variables (plus CLAUDE_* aliases).
type RuntimeEnvMeta struct {
	SessionID      string
	Provider       string
	Model          string
	TranscriptPath string
	ProjectDir     string
	ConfigDir      string
	SkillsDir      string
}

// UserEnvDirs returns the user-level config and skills directories
// (~/.cube and ~/.cube/skills), or empty strings if the home directory is unavailable.
func UserEnvDirs() (configDir, skillsDir string) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", ""
	}
	configDir = confdir.Dir(home)
	return configDir, filepath.Join(configDir, "skills")
}

// RuntimeEnv returns the session, workspace, and skill metadata exported to
// child shell processes (CUBE_SESSION_ID, CUBE_PROVIDER, CUBE_MODEL,
// CUBE_TRANSCRIPT_PATH, CUBE_PROJECT_DIR, CUBE_CONFIG_DIR, CUBE_SKILLS_DIR plus
// their CLAUDE_* aliases). Empty values are omitted.
func RuntimeEnv(meta RuntimeEnvMeta) []string {
	var out []string
	if meta.SessionID != "" {
		out = append(out, EnvPair("SESSION_ID", meta.SessionID)...)
	}
	if meta.Provider != "" {
		out = append(out, EnvPair("PROVIDER", meta.Provider)...)
	}
	if meta.Model != "" {
		out = append(out, EnvPair("MODEL", meta.Model)...)
	}
	if meta.TranscriptPath != "" {
		out = append(out, EnvPair("TRANSCRIPT_PATH", meta.TranscriptPath)...)
	}
	if meta.ProjectDir != "" {
		out = append(out, EnvPair("PROJECT_DIR", meta.ProjectDir)...)
	}
	if meta.ConfigDir != "" {
		out = append(out, EnvPair("CONFIG_DIR", meta.ConfigDir)...)
	}
	if meta.SkillsDir != "" {
		out = append(out, EnvPair("SKILLS_DIR", meta.SkillsDir)...)
	}
	return out
}

// Getenv prefers CUBE_, then SAN_, then CLAUDE_. An explicit empty value
// suppresses fallback.
func Getenv(suffix string) string {
	if v, ok := os.LookupEnv(prefix + suffix); ok {
		return v
	}
	if v, ok := os.LookupEnv(legacyPrefix + suffix); ok {
		return v
	}
	return os.Getenv(aliasPrefix + suffix)
}
