# Getting Started

A 5-minute path from install to first agent turn.

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/suanova/cube/main/install.sh | bash
```

Re-run the same command to upgrade. To uninstall, append `-s uninstall`.

For Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/suanova/cube/main/install.ps1 | iex
```

Or build from source with Go 1.26.9 or newer:

```bash
git clone https://github.com/suanova/cube.git
cd cube
go build -o cube ./cmd/cube
```

Run the resulting `./cube` directly or place it on your `PATH`. Cube is a
single native Go executable; no Node.js or Python is required. Built-in signed
updates are disabled until Cube signing is provisioned.

## First Run

```bash
cube
```

On first launch, Cube drops into the TUI. Type `/models` to connect a
provider — you will be asked for an API key (or routed through Vertex AI
for Anthropic). Supported providers and the env var each one reads:

| Provider | Variable |
|---|---|
| Anthropic | `ANTHROPIC_API_KEY` (or Vertex AI) |
| OpenAI | `OPENAI_API_KEY` |
| Google | `GOOGLE_API_KEY` (or Vertex AI) |
| Moonshot | `MOONSHOT_API_KEY` |
| Alibaba | `DASHSCOPE_API_KEY` |
| MiniMax | `MINIMAX_API_KEY` |
| MiMo | `MIMO_API_KEY` |
| Z.ai (GLM / GLM Coding Plan) | `BIGMODEL_API_KEY` |
| DeepSeek | `DEEPSEEK_API_KEY` |
| Ollama (local) | `OLLAMA_BASE_URL` (default `http://localhost:11434/v1`) |
| SenseNova | `SENSENOVA_API_KEY` |
| Agnes-AI | `AGNESAI_API_KEY` |

You can also set them in `.env` or `~/.cube/providers.json`.

At startup, variables defined in a trusted launch directory's `.env` override
inherited shell values for Cube and its child processes, except
`CUBE_TRUST_WORKSPACE`. Variables not in the file keep their inherited values.
This includes endpoints such as `JIRA_BASE_URL`, proxies, and certificate
settings: check where requests will go before trusting a directory. Any `.env`
outside your home directory requires workspace trust before Cube loads it;
running `/trust` (or approving the trust prompt) loads it immediately.

Two providers take a subscription instead of a key: **ChatGPT Subscription**
(OpenAI) and **Copilot Subscription** (GitHub Copilot). Pick either in
`/models` and Cube opens the browser to sign in — Copilot shows an
eight-character code to type on the GitHub page it opens.

## First Turn

Type a prompt and press `Enter`:

```
> explain what this repo does
```

Cube reads your project, plans, and acts. Tool calls (file reads,
edits, bash) trigger a permission prompt by default — press `Y` to
approve once, `A` to approve-all for this session.

## Cheat Sheet

| Action | Key / command |
|---|---|
| Approve pending tool call | `Y` |
| Approve all pending of this kind | `A` |
| Reject pending tool call | `N` |
| Toggle permission mode | `Shift+Tab` |
| Paste clipboard (image or text) | `Ctrl+V` (macOS / Linux), `Alt+V` (Windows / WSL) |
| Expand tool details | `Ctrl+O` |
| Cancel in-flight turn | `Ctrl+C` |
| Exit | `Ctrl+D` or `/exit` |
| List commands, skills and keys | `/help` |
| Switch model | `/models` |
| Switch persona | `/persona` |
| Save / resume session | `cube --continue`, `cube --resume` |

## One-Shot and Piped Modes

```bash
cube "explain this function"          # one-shot, prints answer and exits
cat main.go | cube "review"           # piped input
cube --continue                       # resume the last session
```

## Where Configuration Lives

| Scope | Path | What it holds |
|---|---|---|
| User | `~/.cube/providers.json` | Provider connections, current model |
| User | `~/.cube/models.json` | Corrections to model windows, prices, reasoning efforts (models.dev shape, keyed by vendor) |
| User | `~/.cube/settings.json` | Permissions, hooks, env, persona, search provider |
| User | `~/.cube/skills/` `~/.cube/agents/` `~/.cube/commands/` `~/.cube/plugins/` | Your personal extensions |
| Project | `<project>/.cube/settings.json` | Per-project overrides |
| Project | `<project>/.cube/{skills,agents,commands}/` | Project-scoped extensions |
| Project | `<project>/AGENTS.md` (and one per subdirectory) | Auto-loaded as project instructions |
| Project | `<project>/AGENTS.local.md` | Same, but git-ignored |

See [`guides/configuration.md`](configuration.md) for the
full schema.

## What to Read Next

- [Writing a skill](writing-a-skill.md) — your first user extension.
- [Writing a subagent](writing-a-subagent.md) — define a parallel agent.
- [Writing a plugin](writing-a-plugin.md) — bundle skills + agents + commands.
- [`docs/concepts/architecture.md`](../concepts/architecture.md) — how the system is built.
- [`guides/slash-commands.md`](slash-commands.md) —
  every `/command`.
