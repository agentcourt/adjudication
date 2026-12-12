# OpenClaw Container Image

`common/openclaw-container/` builds the local Docker image used for OpenClaw lawyers in `adc run`, `aar run`, and `aard run`.  The image is the upstream OpenClaw image with a pinned Brave MCP server installed, so lawyer containers start the server without downloading it from npm.  The default image name is `agentcourt-openclaw`, and each runtime can override it with `--openclaw-image`.

## Files

| Path | Purpose |
| --- | --- |
| `Dockerfile` | Copies `@brave/brave-search-mcp-server@2.2.0`, installed under `/opt/brave-search-mcp` in a Debian build stage, into `ghcr.io/openclaw/openclaw:2026.12.6`, pinned by digest.  OpenClaw added GPT-6.2 Sol, the default lawyer model, in v2026.10.34. |
| `build-image.sh` | Runs `docker build` for the local image. |

## Build

Run this command from the repository root:

```bash
common/openclaw-container/build-image.sh
```

`OPENCLAW_CONTAINER_IMAGE` overrides the tag.  The `OPENCLAW_BASE_IMAGE` build argument selects another upstream image.

## Runtime Use

`--lawyer-search` chooses the web search tools of OpenClaw lawyers.  With `openai`, the default, an OpenClaw lawyer has no search tool.  The runners start each turn with `openclaw agent --local`, which OpenClaw runs as a one-shot turn without Codex's native tools ([agent command](https://docs.openclaw.ai/cli/agent)).  OpenClaw then sets Codex's `web_search` to `disabled`, and with no managed provider set it adds no search tool of its own.  A turn through an OpenClaw Gateway keeps the native tools, and Codex's hosted search appears there as `web.run` inside Code Mode.  With `brave`, the runtime turns that search off with `tools.web.search.enabled: false`.  With `brave` or `both`, the startup command runs `openclaw mcp set brave` with a stdio server that runs Brave's MCP server with only `brave_web_search` and `brave_news_search` enabled, and the container receives `BRAVE_API_KEY`.

OpenClaw does not pass its environment to stdio MCP servers.  The server entry names the key as `"BRAVE_API_KEY": "${BRAVE_API_KEY}"`, and OpenClaw substitutes the variable.  In OpenClaw 2026.7.1, `openclaw mcp show` printed the substituted key in clear text, although the OpenClaw documentation says it redacts environment values, so do not run `show` on a lawyer container.  The model can read `BRAVE_API_KEY` through its shell.  The image contains no browser.
