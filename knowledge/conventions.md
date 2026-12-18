# Cube fork conventions

Cube follows [genai-io/san](https://github.com/genai-io/san) while keeping its own distribution and configuration. The Go module and import paths remain `github.com/genai-io/san`.

| Surface | Cube | Compatibility |
| --- | --- | --- |
| CLI and artifacts | `cube`, `cmd/cube`, `cube_*` | Install and release URLs point to `suanova/cube`. |
| Config roots | `~/.cube/`, `.cube/` | Use the corresponding `.san/` root when it exists and `.cube/` does not. |
| Environment | `CUBE_*` | Accept the legacy `SAN_*` aliases; settings that also accept `CLAUDE_*` keep that fallback. |
| Instructions | `AGENTS.md`, `AGENTS.local.md` | Keep reading legacy `CUBE.md` and `SAN.md` (and local variants) where supported. |
| Plugin metadata | `.cube-plugin/` | Keep reading `.san-plugin/` and `.claude-plugin/`. |

## Upstream sync

`.github/workflows/upstream-sync.yml` checks `genai-io/san#main` on Sundays at 22:00 UTC. `knowledge/mappings.yaml` records the upstream checkpoint. Keep Cube's binary and config compatibility, and leave Cube's existing skill definitions unchanged. Do not import upstream project skills or examples that embed them. Squash scoped sync PRs so excluded files stay out of Cube's commit history.

An upstream sync does not publish a Cube release. Cube's updater must use a Cube-owned signing key, never San's. See [release operations](../docs/operations/release.md) before tagging or publishing.
