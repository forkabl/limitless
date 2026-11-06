# Limitless

Limitless is a lightweight workspace manager for repositories, environments, workstreams, and agent sessions. It is being built alongside [Litelist](https://github.com/forkabl/litelist), a shared task list, and [Litegit](https://github.com/forkabl/litegit), a future Git backend.

The current phase is planning and development environment setup. There is no workspace CLI, application database, hosted service, MCP server, or TUI yet.

## Start here

- [Implementation plan](docs/PLAN.md): decisions, phases, and acceptance criteria.
- [Architecture research](docs/ARCHITECTURE.md): product boundaries, platform constraints, and primary sources.
- [Development environment](docs/ENVIRONMENT.md): pinned tooling and shell entry.
- [Bootstrap record](docs/BOOTSTRAP.md): repository identities and local setup.
- [Forkabl workspace definition](workspaces/forkabl.toml): initial portable configuration draft.

## Working model

A workspace groups repositories and shared context. A workstream records a piece of work and its sessions. A worktree is optional: create one when the work needs an independent checkout, and reuse it when resuming that workstream.

Configuration and skills describe intent and workflow policy. A small core library and CLI will own validated state changes, Git operations, and SQLite records. State lives outside disposable checkouts. Environment tooling remains a separate dependency, initially devenv on Nix.

The first implementation will use Limitless to track its own development. GitHub remains the source host while Litegit is researched. Shared tasks will move into Litelist only after its concurrency and retry semantics are validated. Presentation will be generated for the viewer from structured state; MCP and a prompt-driven TUI are later interfaces over the same core.
