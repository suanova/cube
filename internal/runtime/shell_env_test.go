package runtime

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/genai-io/san/internal/core"
	"github.com/genai-io/san/internal/infra/confdir"
	"github.com/genai-io/san/internal/infra/shell"
	"github.com/genai-io/san/internal/plugin"
	"github.com/genai-io/san/internal/session"
	"github.com/genai-io/san/internal/tool/perm"
	_ "github.com/genai-io/san/internal/tool/register"
	sdkagent "github.com/genai-io/sdk-go/pkg/agent"
	"github.com/genai-io/sdk-go/pkg/ai"
	"github.com/genai-io/sdk-go/pkg/ai/aitest"
)

func TestBuildAgentExportsRuntimeEnvToShell(t *testing.T) {
	sh, err := shell.DefaultShell()
	if err != nil {
		t.Skip("no shell available")
	}
	toolName := "Bash"
	cmd := `printf '%s|%s|%s|%s|%s|%s|%s|%s\n' "$CUBE_SESSION_ID" "$CUBE_PROVIDER" "$CUBE_MODEL" "$CUBE_TRANSCRIPT_PATH" "$CUBE_PROJECT_DIR" "$CUBE_CONFIG_DIR" "$CUBE_SKILLS_DIR" "$CUBE_PLUGIN_ROOT"`
	if sh.Kind == shell.ShellPowerShell {
		toolName = "PowerShell"
		cmd = `Write-Output "$($env:CUBE_SESSION_ID)|$($env:CUBE_PROVIDER)|$($env:CUBE_MODEL)|$($env:CUBE_TRANSCRIPT_PATH)|$($env:CUBE_PROJECT_DIR)|$($env:CUBE_CONFIG_DIR)|$($env:CUBE_SKILLS_DIR)|$($env:CUBE_PLUGIN_ROOT)"`
	}
	inputJSON, err := json.Marshal(map[string]any{"command": cmd})
	if err != nil {
		t.Fatal(err)
	}

	home := t.TempDir()
	t.Setenv("HOME", home)
	cwd := t.TempDir()
	store, err := session.OpenStore(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	owner, err := store.Create(t.Context(), session.CreateOptions{InitialCWD: cwd})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = owner.Close() }()

	plugins := plugin.NewRegistry()
	plugins.Register(&plugin.Plugin{
		Manifest: plugin.Manifest{Name: "demo"},
		Path:     "/plugins/demo",
		Enabled:  true,
	})

	driver := aitest.New(
		aitest.Replies(ai.Response{
			Content:    ai.Content{ai.ToolCallBlock(ai.ToolCall{ID: "call-1", Name: toolName, Input: string(inputJSON)})},
			StopReason: ai.StopToolUse,
		}),
		aitest.Says("done"),
	)
	var toolOutput string
	ag, gate, err := buildAgent(BuildParams{
		SessionID:  owner.ID(),
		Provider:   compactRecordingProvider{driver},
		ModelID:    "test-model-1",
		MaxTokens:  64,
		CWD:        cwd,
		Recording:  owner,
		Plugins:    plugins,
		PluginRoot: func() string { return "/plugins/demo" },
		PermissionRules: func(string, map[string]any) PermDecisionResult {
			return PermDecisionResult{Decision: perm.Permit, By: session.ByConfig}
		},
		OnEvent: func(ev core.Event) {
			if end, ok := ev.(sdkagent.ToolEnd); ok {
				toolOutput = end.Result.Content.Text()
			}
		},
	}, withoutOutbox())
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()

	ag.Append(core.UserMessage("check env", nil))
	if _, err := ag.ThinkAct(t.Context()); err != nil {
		t.Fatal(err)
	}

	cfgDir := confdir.Dir(home)
	want := strings.Join([]string{owner.ID(), "compact-test", "test-model-1", owner.Path(), cwd, cfgDir, filepath.Join(cfgDir, "skills"), "/plugins/demo"}, "|")
	if !strings.Contains(toolOutput, want) {
		t.Fatalf("shell output %q did not contain expected runtime env %q", toolOutput, want)
	}
}
