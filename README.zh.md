<div align="center">
  <p>
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="assets/logo-lockup-dark.svg">
      <img src="assets/logo-lockup-light.svg" alt="Cube" width="192">
    </picture>
  </p>
  <p><strong>开销最小，Agent 最强。</strong></p>
  <p>单个原生 Go 二进制里的开源终端 AI Coding Agent —— 不绑定模型，上下文精简，支持 MCP、Skills 与多 Agent 协作。</p>
  <p>
    <a href="https://github.com/suanova/cube/releases"><img src="https://img.shields.io/github/v/release/suanova/cube?style=flat-square" alt="Release"></a>
    <a href="docs/guides/getting-started.md"><img src="https://img.shields.io/badge/%E5%BF%AB%E9%80%9F%E5%BC%80%E5%A7%8B-0d9488?style=flat-square" alt="快速开始"></a>
    <a href="docs/index.md"><img src="https://img.shields.io/badge/%E6%96%87%E6%A1%A3-0d9488?style=flat-square" alt="文档"></a>
    <a href="https://www.producthunt.com/products/san?launch=san"><img src="https://img.shields.io/badge/Upstream%20San%20on%20Product%20Hunt-da552f?style=flat-square&logo=producthunt&logoColor=white" alt="Upstream San on Product Hunt"></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-blue?style=flat-square" alt="License"></a>
  </p>
  <p>
    <a href="README.md">English</a> · <strong>简体中文</strong>
  </p>
  <p>
    <a href="https://genai-io.github.io/san/intro.html?variant=readme"><picture>
      <source media="(prefers-color-scheme: dark)" srcset="assets/san-intro-dark.gif">
      <img src="assets/san-intro.gif" alt="上游 San 动态简介" width="100%">
    </picture></a>
  </p>
  <sub><a href="https://genai-io.github.io/san/intro.html?variant=readme">观看上游 San 的高清介绍 ↗</a></sub>
</div>

## 为什么选 Cube

- **小而快** —— 单个原生 Go 二进制，保持精简的上下文开销，无需 Node.js 或 Python。
- **更少预设的 Agent 框架** —— 不绑定模型厂商，通过统一接口，使用 system prompt、persona、skills 和工具塑造 Agent 行为。
- **多 Agent 协作** —— 子 Agent 协作、跨会话消息通信与动态工作流。
- **控制与可观测性** —— 配置执行权限，检查模型上下文与工具调用。

[功能](docs/features.zh.md) · [架构](docs/concepts/architecture.md)

> Cube 是 [San](https://github.com/genai-io/san) 的分支。San 即「三」，得名于《道德经》的「三生万物」。可执行文件为 `cube`，Go 模块与导入路径仍为 `github.com/genai-io/san`。

## 安装

**macOS / Linux**

```bash
curl -fsSL https://raw.githubusercontent.com/suanova/cube/main/install.sh | bash
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/suanova/cube/main/install.ps1 | iex
```

<details>
<summary><b>其他安装方式、更新与卸载</b></summary>

**卸载**

```bash
# macOS / Linux
curl -fsSL https://raw.githubusercontent.com/suanova/cube/main/install.sh | bash -s uninstall
```

```powershell
# Windows (PowerShell)
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/suanova/cube/main/install.ps1))) uninstall
```

**从源码构建（Go 1.26.9+）**

```bash
git clone https://github.com/suanova/cube.git
cd cube
go build -o cube ./cmd/cube
mkdir -p ~/.local/bin && mv cube ~/.local/bin/
```

**更新**

在 Cube 配置签名之前，内置签名更新保持禁用。要获取已发布的 Cube 版本，请重新运行安装脚本；源码安装则请更新检出内容后重新构建。

此版本使用[新的会话存储](docs/packages/session.md)，不会转换或恢复旧版 Cube 会话。如需继续使用旧会话，请备份配置目录并保留旧版二进制文件。

</details>

## 使用

运行 `cube`，按提示选择模型并添加 API key。

```bash
cube                          # 交互模式
cube "解释这个函数"            # 一次性运行
cube -p "做某件事"             # print 模式（无 TUI），可管道
cube --continue               # 恢复最近的会话
cube --resume                 # 选择历史会话恢复
```

使用 `cube --help` 查看命令行选项，使用 `/help` 查看交互命令。

Cube 使用 `~/.cube/` 和项目的 `.cube/`。`CUBE_*` 环境变量、`AGENTS.md` 和旧版 San 回退规则见[配置指南](docs/guides/configuration.md)。

## 上游基准测试：San vs Claude Code

以下为上游 San 的测试结果，并非 Cube 实测数据。在 Apple Silicon 上对比 [Claude Code](https://claude.ai/code) v2.1.112，使用相同模型（`claude-sonnet-4-6`）：

| 指标 | San | Claude Code | 优势 |
|--------|---------|-------------|-----------|
| 下载大小 | 12 MB | 63 MB（+ Node.js 112 MB） | **小 5 倍** |
| 磁盘占用 | 38 MB | 175 MB | **小 4.6 倍** |
| 启动耗时 | ~0.01s | ~0.20s | **快 20 倍** |
| 启动内存 | ~32 MB | ~189 MB | **省 5.8 倍** |
| 简单任务 | ~2.4s / 39 MB | ~10.4s / 286 MB | **快 4.3 倍、省内存 7.3 倍** |
| 工具调用任务 | ~3.3s / 39 MB | ~26.0s / 285 MB | **快 7.9 倍、省内存 7.2 倍** |
| 框架上下文开销* | ~2.3k token | ~20.9k token | **省约 9 倍** |

<sub>*上下文开销 = 空回合下的 system prompt + 工具 schema，单独在 San v1.22.0 与 Claude Code v2.1.220 上测量，[方法见此](docs/operations/benchmark.md#7-context-overhead-first-turn)；其余各行来自 v1.13.2 / v2.1.112 那次测试。</sub>

特性大体可比 —— 差距来自客户端开销，不是能力缺斤少两。详见 [Cube 对比 Claude Code](https://genai-io.github.io/san/vs-claude-code.zh.html) 与 [`docs/operations/benchmark.md`](docs/operations/benchmark.md)。

## 文档

- [在线文档](https://genai-io.github.io/san/docs.zh.html) · [支持模型](https://genai-io.github.io/san/models.zh.html) · [Cube 对比 Claude Code](https://genai-io.github.io/san/vs-claude-code.zh.html) · [博客](https://genai-io.github.io/san/blog.zh.html) —— 在官网直接阅读指南、模型接入说明、博客与详细对比。
- [开始使用](docs/guides/getting-started.md) —— 安装 Cube，运行第一个会话。
- [功能清单](docs/features.zh.md) · [上游 San 功能博客](docs/blogs/index.md) —— 按功能浏览，或从实际场景入手。
- [操作指南](docs/guides/index.md) —— 配置和扩展 Cube。
- [文档总览](docs/index.md) —— 查找概念说明、包实现和贡献者资料。

## 相关项目

- [Claude Code](https://claude.ai/code) —— Anthropic 的 AI 编程助手
- [Aider](https://github.com/Aider-AI/aider) —— 终端中的 AI 结对编程
- [Continue](https://github.com/continuedev/continue) —— 开源 AI 编程助手

## 上游 San 社区

两个入口 —— 国内用微信，海外用 Slack，欢迎入群一起讨论：

- **微信** — 关注公众号「极客外传」· 回复 `cube` 或 `三` 入群
- **Slack** — [点击加入 Slack](https://join.slack.com/t/sanaico/shared_invite/zt-3zvfr8v6f-dchFpvpufY7fKA7tG7lhIg)

## 贡献

欢迎贡献！请阅读 [CONTRIBUTING.md](CONTRIBUTING.md) 中的指南。

## 许可证

Apache License 2.0 —— 详见 [LICENSE](LICENSE)。
