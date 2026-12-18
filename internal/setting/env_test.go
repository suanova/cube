package setting

import (
	"slices"
	"testing"
)

func TestRuntimeEnv(t *testing.T) {
	got := RuntimeEnv(RuntimeEnvMeta{
		SessionID:      "sess-42",
		Provider:       "anthropic",
		Model:          "claude-4",
		TranscriptPath: "/tmp/transcript.jsonl",
		ProjectDir:     "/tmp/project",
		ConfigDir:      "/home/u/.cube",
		SkillsDir:      "/home/u/.cube/skills",
	})
	want := []string{
		"CUBE_SESSION_ID=sess-42", "SAN_SESSION_ID=sess-42", "CLAUDE_SESSION_ID=sess-42",
		"CUBE_PROVIDER=anthropic", "SAN_PROVIDER=anthropic", "CLAUDE_PROVIDER=anthropic",
		"CUBE_MODEL=claude-4", "SAN_MODEL=claude-4", "CLAUDE_MODEL=claude-4",
		"CUBE_TRANSCRIPT_PATH=/tmp/transcript.jsonl", "SAN_TRANSCRIPT_PATH=/tmp/transcript.jsonl", "CLAUDE_TRANSCRIPT_PATH=/tmp/transcript.jsonl",
		"CUBE_PROJECT_DIR=/tmp/project", "SAN_PROJECT_DIR=/tmp/project", "CLAUDE_PROJECT_DIR=/tmp/project",
		"CUBE_CONFIG_DIR=/home/u/.cube", "SAN_CONFIG_DIR=/home/u/.cube", "CLAUDE_CONFIG_DIR=/home/u/.cube",
		"CUBE_SKILLS_DIR=/home/u/.cube/skills", "SAN_SKILLS_DIR=/home/u/.cube/skills", "CLAUDE_SKILLS_DIR=/home/u/.cube/skills",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("RuntimeEnv() = %v, want %v", got, want)
	}
	if empty := RuntimeEnv(RuntimeEnvMeta{}); len(empty) != 0 {
		t.Fatalf("RuntimeEnv with empty fields = %v, want empty", empty)
	}
}
