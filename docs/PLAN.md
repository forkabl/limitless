# Limitless implementation plan

Build a lightweight workspace manager that keeps humans and agents aligned on work. Begin with reliable local records and a small command interface, use it for its own development, and add shared services and presentation only after the underlying state is dependable.

## Current phase

The authorized scope is repository setup, environment setup, and planning. Product code, database schemas, skills that assume nonexistent commands, cloud provisioning, deployments, MCP, and TUI implementation are deferred.

The current deliverables are private repositories under forkabl, the browser rename, a local workspace beside Zora, a pinned development environment, a portable workspace definition draft, and this plan. See BOOTSTRAP.md for the completion record and ENVIRONMENT.md for validation.

## Product boundaries

| Product | Responsibility | First deliverable |
| --- | --- | --- |
| Limitless | Local workspace, repository, workstream, checkout, environment, and session coordination | One complete start-to-resume workstream |
| Litelist | Shared ordered tasks and validated batch mutations | One list safely edited by two actors |
| Litegit | Git transport, objects, refs, and repository access control | A measured compatibility spike |
| Limitless Browser | Existing browser experiment | Preserved as a private browser spike |

GitHub remains the development source host. Limitless must not depend on unfinished Litegit or Litelist services to start working.

## Agreed design direction

- Keep workspace definitions, non-secret environment settings, and policy in Git.
- Use devenv on Nix for the initial development environment. Keep product logic independent of its configuration.
- Put validated operations in one small core library, with a CLI as its initial interface. Skills guide how an agent combines those operations.
- Store local records in SQLite outside repositories and worktrees. Use stable IDs independently of paths.
- Model workstreams independently of worktrees. Research can have sessions without a checkout; independent edits or branch state can acquire one later.
- Record provider session IDs together with provider, location, working directory, and a transcript reference when supported. Resume capability is provider-specific.
- Derive human, manager, and agent views from structured records and evidence. Generated summaries never replace the source records.
- Add MCP, remote synchronization, and the prompt-driven mini TUI when their concrete workflows are ready.

## Phase 1 Local workstream slice

Choose the implementation language based on reliable SQLite support, packaging, subprocess handling, and provider integration. Define the initial record model and command contract before adding broad features.

Implement enough to register the Forkabl workspace and its three repositories, start a workstream, attach an optional checkout, register a real agent session, list the work, resume it, and archive checkout resources while retaining history. Register sessions through a launcher or a supported provider hook, with reconciliation for externally started sessions.

The workstream for implementing Limitless is the first real dataset. Keep lightweight bootstrap notes until the implementation can import or register them; do not claim the tool already tracks itself.

Acceptance criteria:

- A research-only workstream creates no worktree.
- Independent parallel code work gets distinct checkout state; resuming reuses the correct checkout.
- A workstream can span more than one repository and preserve earlier research sessions.
- Session registration is retry-safe and concurrent registration does not duplicate records.
- Interrupted Git/filesystem operations can be reconciled with database records.
- Archiving a checkout preserves workstream history and session references. Checkout removal refuses to proceed while dirty files, untracked work, or unpushed commits remain unless they are durably preserved or the user explicitly authorizes discarding them.
- Missing sessions or unavailable cloud execution locations produce actionable status rather than a false resume success.
- Routine commands produce concise human output and structured output for agents.

## Phase 2 Shared task coordination

Agree on Litelist's small task model, ordered batch semantics, list revision checks, idempotency contract, and identity model. Implement one shared list and link its tasks to Limitless workstreams.

Acceptance criteria include two actors updating concurrently, retried requests after a lost response, atomic failure of an invalid batch, deterministic ordering, and manager-visible blockers and evidence. Backend selection follows these semantics. Do not add boards, workflow builders, or a broad project-management suite.

## Phase 3 Litegit feasibility and adoption gate

Treat Cloudflare R2 as the provisional interpretation of the requested S3-compatible storage. Confirm that name before provisioning storage. Evaluate a Worker transport/auth layer, immutable R2 content, and coordinated mutable refs; select a Git engine only after measuring it.

Use ordinary Git clients to test clone, fetch, push, branches, tags, concurrent stale pushes, malformed packs, interrupted uploads, and revoked credentials. Measure realistic histories, memory, CPU, transfer size, and object requests. Establish supported limits, backup/restore, and recovery before moving authoritative source hosting from GitHub.

This research can proceed independently of the local Limitless slice. Platform constraints and candidate architecture are in ARCHITECTURE.md.

## Phase 4 Presentation and remote continuity

Add on-demand views for developers, managers, and agents, followed by the prompt-driven mini TUI. Every view uses the same validated operations. Introduce MCP if a client needs structured tools or remote access. Define shared versus machine-local ownership and conflicts before implementing synchronization.

## Decisions still open

- Limitless implementation language and packaging format.
- The first supported agent integration and its supported session registration/resume mechanism.
- Exact local state location and backup/export behavior.
- Shared-service authentication and the scope of task ownership.
- Litegit's storage name, protocol capabilities, Git engine, and supported repository sizes.

Resolve each decision at its phase boundary. Litegit decisions do not block building the first local Limitless slice.
