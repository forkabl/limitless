# Session recording

Both Codex and Claude Code call the same Go command from their `SessionStart`
hooks, passing the event's JSON on stdin:

```sh
limitless session record --harness codex --supports-resume
limitless session record --harness claude-code --supports-resume
```

The recorder finds the nearest `workspace.toml` above the event's absolute `cwd`,
crossing repository boundaries and resolving symlinks. It quietly does nothing
outside a workspace. State lives at `<workspace>/.limitless/state.sqlite`, so
deleting a worktree does not delete its session records.

Each row in `sessions` contains `harness`, `session_id`, `supports_resume`, and
`recorded_at` (UTC RFC 3339). The `(harness, session_id)` pair is unique. Repeated
startup, resume, and compaction events preserve the original row and timestamp;
a new session ID creates a new row. Resume support describes the harness's
capability, not whether a particular session's transcript is still available.
Omitting `--supports-resume` records false.

The CLI initializes the schema transactionally and waits briefly for concurrent
writers. It emits no stdout. Errors produce a diagnostic on stderr and exit 1,
which is nonblocking for these session-start hooks. Input is limited to 1 MiB;
`hook_event_name: "SessionStart"`, a nonempty `session_id`, and an absolute `cwd`
are required. Extra fields are ignored. Transcript contents are never read.

## Install

Build a stable binary outside disposable worktrees:

```sh
GOBIN="$HOME/.local/bin" mise exec -- go install ./cmd/limitless
```

Merge the `SessionStart` entry from each template into the corresponding file,
preserving other hooks and settings. Add each entry only once:

| Template | User configuration |
| --- | --- |
| `hooks/codex.json` | `${CODEX_HOME:-$HOME/.codex}/hooks.json` |
| `hooks/claude-code.json` | `~/.claude/settings.json` |

The templates use the explicit binary path `$HOME/.local/bin/limitless`, so they
do not depend on shell activation or another `limitless` executable on PATH.
Codex requires reviewing and trusting the new hook through `/hooks` before it
will run. Restart existing harness sessions after installing the hook settings.

Test with a new session and then resume that session in each harness. Inspect
the resulting rows with:

```sh
sqlite3 /path/to/workspace/.limitless/state.sqlite \
  'SELECT harness, session_id, supports_resume, recorded_at FROM sessions;'
```

Hook formats: [Codex](https://learn.chatgpt.com/docs/hooks) and
[Claude Code](https://code.claude.com/docs/en/hooks#sessionstart).
