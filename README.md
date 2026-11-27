# Limitless

A small CLI for working with coding agents across a multi-repository workspace.

A workspace is any folder with a `workspace.toml` file at its root. Repositories and worktrees inside it share the workspace's local state, stored in `.limitless/state.sqlite`.

**Status: early.** Today Limitless records the coding agent sessions started inside a workspace, so they can be found and resumed later, even after the worktree they ran in is deleted.

## Install

Requires Go 1.27 or later.

```sh
go install github.com/forkabl/limitless/cmd/limitless@latest
```

This installs `limitless` into `$(go env GOPATH)/bin`, or `$GOBIN` if set.

## Record agent sessions

Codex and Claude Code both run the same command from their `SessionStart` hooks:

```sh
limitless session record --harness claude-code --supports-resume
limitless session record --harness codex --supports-resume
```

The hook passes the session's JSON on stdin. Limitless finds the nearest `workspace.toml` above the session's working directory and records the harness, session ID, and start time. Outside a workspace it does nothing. It never reads transcripts and never blocks the session: errors go to stderr and the agent starts anyway.

To enable it, merge the hook templates into your agent settings:

| Template | Merge into |
| --- | --- |
| [`hooks/claude-code.json`](hooks/claude-code.json) | `~/.claude/settings.json` |
| [`hooks/codex.json`](hooks/codex.json) | `${CODEX_HOME:-$HOME/.codex}/hooks.json` |

The templates call `$HOME/.local/bin/limitless`. Install there with `GOBIN="$HOME/.local/bin" go install github.com/forkabl/limitless/cmd/limitless@latest`, or edit the path. Then restart your agent sessions. Codex also asks you to review and trust the new hook through `/hooks`.

List recorded sessions:

```sh
sqlite3 /path/to/workspace/.limitless/state.sqlite \
  'SELECT harness, session_id, supports_resume, recorded_at FROM sessions;'
```

See [session recording](docs/session-hooks.md) for the input format, storage rules, and testing.

## Develop

Go is pinned in [`mise.toml`](mise.toml); run `mise install`, or use any Go 1.27 or later.

```sh
go test ./...
go vet ./...
go run ./cmd/limitless --help
```

See [development](docs/development.md) for more.
