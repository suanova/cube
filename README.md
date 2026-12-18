<div align="center">
  <p>
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="assets/logo-lockup-dark.svg">
      <img src="assets/logo-lockup-light.svg" alt="Cube" width="192">
    </picture>
  </p>
  <p><strong>Minimal overhead. Maximum agent.</strong></p>
  <p>Open-source, model-agnostic AI terminal coding agent in one native Go binary — lean context, native speed, MCP, skills, and multi-agent workflows.</p>
  <p>
    <a href="https://github.com/suanova/cube/releases"><img src="https://img.shields.io/github/v/release/suanova/cube?style=flat-square" alt="Release"></a>
    <a href="docs/guides/getting-started.md"><img src="https://img.shields.io/badge/Getting%20Started-0d9488?style=flat-square" alt="Getting Started"></a>
    <a href="docs/index.md"><img src="https://img.shields.io/badge/Docs-0d9488?style=flat-square" alt="Docs"></a>
    <a href="https://www.producthunt.com/products/san?launch=san"><img src="https://img.shields.io/badge/Upstream%20San%20on%20Product%20Hunt-da552f?style=flat-square&logo=producthunt&logoColor=white" alt="Upstream San on Product Hunt"></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-blue?style=flat-square" alt="License"></a>
  </p>
  <p>
    <strong>English</strong> · <a href="README.zh.md">简体中文</a>
  </p>
  <p>
    <a href="https://genai-io.github.io/san/intro.html?variant=readme"><picture>
      <source media="(prefers-color-scheme: dark)" srcset="assets/san-intro-dark.gif">
      <img src="assets/san-intro.gif" alt="Upstream San — animated intro" width="100%">
    </picture></a>
  </p>
  <sub><a href="https://genai-io.github.io/san/intro.html?variant=readme">Watch the full upstream San intro ↗</a></sub>
</div>

## Why Cube

- **Small and fast** — A single native Go binary with minimal context overhead. No Node.js or Python required.
- **A less opinionated harness** — A model-agnostic runtime with a consistent interface for shaping agent behavior through system prompts, personas, skills, and tools.
- **Multi-agent coordination** — Subagents, cross-session messaging, and Flow collaboration blueprints.
- **Control and visibility** — Configure execution permissions and inspect model context and tool calls.

[Features](docs/features.md) · [Architecture](docs/concepts/architecture.md)

> Cube is a fork of [San](https://github.com/genai-io/san) (三), whose name comes from the Dao De Jing’s 三生万物. The executable is `cube`; the Go module and imports retain `github.com/genai-io/san`.

## Installation

**macOS / Linux**

```bash
curl -fsSL https://raw.githubusercontent.com/suanova/cube/main/install.sh | bash
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/suanova/cube/main/install.ps1 | iex
```

<details>
<summary><b>Other installation methods, updates and uninstall</b></summary>

**Uninstall**

```bash
# macOS / Linux
curl -fsSL https://raw.githubusercontent.com/suanova/cube/main/install.sh | bash -s uninstall
```

```powershell
# Windows (PowerShell)
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/suanova/cube/main/install.ps1))) uninstall
```

**Build from source (Go 1.26.9+)**

```bash
git clone https://github.com/suanova/cube.git
cd cube
go build -o cube ./cmd/cube
mkdir -p ~/.local/bin && mv cube ~/.local/bin/
```

**Updates**

Signed updates are disabled until Cube signing is provisioned. Re-run the installer to pick up a published Cube release, or rebuild from a fresh checkout to update a source build.

This version uses a [new session store](docs/packages/session.md). It does not convert or resume sessions from older Cube versions. Back up your config directory and keep the old binary if you need those sessions.

</details>

## Usage

Run `cube`, then choose a model and add its API key when prompted.

```bash
cube                          # interactive
cube "explain this function"  # one-shot
cube -p "do something"        # print mode (no TUI), pipe-friendly
cube --continue               # resume the latest session
cube --resume                 # pick a past session to resume
```

Use `cube --help` for CLI options and `/help` for interactive commands.

Cube uses `~/.cube/` and project `.cube/`. See [configuration](docs/guides/configuration.md) for `CUBE_*` variables, `AGENTS.md`, and legacy San fallback.

## Upstream benchmark: San vs Claude Code

These results are from upstream San, not measurements of Cube. The tests compared San with [Claude Code](https://claude.ai/code) v2.1.112 on Apple Silicon, same model (`claude-sonnet-4-6`):

| Metric | San | Claude Code | Advantage |
|--------|---------|-------------|-----------|
| Download size | 12 MB | 63 MB (+ Node.js 112 MB) | **5x smaller** |
| Disk footprint | 38 MB | 175 MB | **4.6x smaller** |
| Startup time | ~0.01s | ~0.20s | **20x faster** |
| Startup memory | ~32 MB | ~189 MB | **5.8x less** |
| Simple task | ~2.4s / 39 MB | ~10.4s / 286 MB | **4.3x faster, 7.3x less memory** |
| Tool-use task | ~3.3s / 39 MB | ~26.0s / 285 MB | **7.9x faster, 7.2x less memory** |
| Harness context* | ~2.3k tokens | ~20.9k tokens | **~9x leaner** |

<sub>*Context overhead is system prompt + tool schemas on an empty first turn, measured separately on San v1.22.0 vs Claude Code v2.1.220 — see [method](docs/operations/benchmark.md#7-context-overhead-first-turn). All other rows are from the v1.13.2 / v2.1.112 run.</sub>

Comparable feature sets — the gap is client-side overhead, not capability. See the [full Cube vs Claude Code comparison](https://genai-io.github.io/san/vs-claude-code.html) and [`docs/operations/benchmark.md`](docs/operations/benchmark.md).

## Documentation

- [Online docs](https://genai-io.github.io/san/docs.html) · [Supported models](https://genai-io.github.io/san/models.html) · [Cube vs Claude Code](https://genai-io.github.io/san/vs-claude-code.html) · [Blog](https://genai-io.github.io/san/blog.html) — browse rendered guides, model setup, blogs, and benchmark comparison on the web.
- [Get started](docs/guides/getting-started.md) — install Cube and run your first session.
- [Features](docs/features.md) · [Upstream San blog](docs/blogs/index.md) — browse capabilities or see them in use.
- [Guides](docs/guides/index.md) — configure and extend Cube.
- [Documentation index](docs/index.md) — find concepts, package internals, and contributor resources.

## Related Projects

- [Claude Code](https://claude.ai/code) — Anthropic's AI coding assistant
- [Aider](https://github.com/Aider-AI/aider) — AI pair programming in terminal
- [Continue](https://github.com/continuedev/continue) — Open-source AI code assistant

## Community

Upstream San community channels:

- **WeChat** — 关注公众号「极客外传」· 回复 `cube` 或 `三` 入群
- **Slack** — [Join upstream San’s Slack](https://join.slack.com/t/sanaico/shared_invite/zt-3zvfr8v6f-dchFpvpufY7fKA7tG7lhIg)

## Contributing

Contributions welcome! See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

Apache License 2.0 - see [LICENSE](LICENSE) for details.
