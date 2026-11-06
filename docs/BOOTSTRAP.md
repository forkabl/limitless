# Forkabl bootstrap record

Date: 2026-11-06.

## Repository setup

All four repositories are private and owned by the forkabl GitHub organization.

| Repository | Purpose |
| --- | --- |
| https://github.com/forkabl/limitless | New workspace manager |
| https://github.com/forkabl/litegit | Future lightweight Git backend |
| https://github.com/forkabl/litelist | Future shared task list |
| https://github.com/forkabl/limitless-browser | Existing browser experiment, description: Browser spike |

The browser repository was renamed in place, preserving its history. The new limitless repository has a separate identity and history.

## Local layout

The workspace root is `~/projects/forkabl`, alongside `~/projects/zora`.

```text
~/projects/forkabl/
  limitless/
  litegit/
  litelist/
```

The empty `~/projects/personal/experiments/devenv-spike` repository was moved into `~/projects/forkabl/limitless`. A compatibility symlink at the previous path keeps the active session's working directory usable. New sessions should open the new path directly.

The existing browser checkout remains at `~/projects/personal/limitless-workspace/limitless`, beside its Chromium build dependencies. Its origin now points explicitly to `forkabl/limitless-browser`, because the previous URL identifies the new workspace manager.

The separate personal repositories `arhamj/forkabl` and `arhamj/limitless` were left untouched.

## Current work record

The bootstrap workstream covers repository identities, relocation, environment setup, and planning. It needs no worktree because no competing product implementation is being isolated.

GitHub setup, architecture research, and local environment setup were handled as separate agent tasks. Product implementation has not started. No live application SQLite database, shared task service, Git service, cloud resources, or TUI was created.

This record is a manual starting point for later dogfooding. A future session registry must capture actual provider identifiers through supported integrations; this document does not substitute guessed identifiers.
