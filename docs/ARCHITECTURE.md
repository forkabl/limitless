# Forkabl architecture research and staged plan

Research date: 2026-11-06. This is a planning artifact. No product implementation, Cloudflare provisioning, or deployment is included in the current phase.

## Product boundaries

| Repository | Owns | Relationship |
| --- | --- | --- |
| `forkabl/limitless` | Workspace definitions, repository discovery, workstreams, optional worktrees, environment execution, and agent session references | Coordinates development and links the other products |
| `forkabl/litelist` | Shared tasks, ordering, status, ownership, revisions, and batch mutations | Provides the shared task truth for humans and agents |
| `forkabl/litegit` | Git transport, repository objects and refs, and minimal repository access control | Future Git hosting option; GitHub remains the bootstrap origin |
| `forkabl/limitless-browser` | Existing browser experiment | Preserved separately as a private browser spike |

Use the latest requested spellings `litegit` and `litelist`. Interpret the earlier storage name `r3` as a provisional reference to Cloudflare **R2**, whose API is S3-compatible with documented differences. Confirm before selecting a storage adapter; do not assume every S3 feature exists. [R2 S3 compatibility](https://developers.cloudflare.com/r2/api/s3/api/)

## Limitless: current design direction

Keep portable manifests and workflow policy in Git. Skills guide decisions, while a small shared library and CLI eventually own state changes. SQLite stores machine-local records outside disposable worktrees. MCP and the prompt-driven TUI remain optional interfaces over the same core, introduced only when an actual client requires them.

A workstream is the durable unit. It can have zero or more repository checkouts and many sessions. Research and planning do not require new worktrees; isolated changes, independent branch state, or concurrent execution can create one later. Resuming a workstream should reuse its existing resources when suitable.

Proposed records are workspace, repository, workstream, checkout, session, and operation status. Keep stable IDs separate from local paths. Sessions need provider identity, provider session ID, execution location, working directory, timestamps, and transcript location when available. A launcher or supported lifecycle hook should register them; discovery reconciles sessions created elsewhere. Do not promise that an arbitrary session ID can be resumed across providers or machines.

Use short SQLite transactions, uniqueness constraints, a bounded busy timeout, and retry-safe commands. SQLite WAL allows readers alongside a writer, but only one writer can commit at a time and the participating processes must be on the same host. Therefore, do not put the live database in an S3 bucket or shared network folder. A later synchronization service exchanges records or operations; it does not copy an open database file between machines. [SQLite WAL](https://www.sqlite.org/wal.html)

Git operations and SQLite changes cannot share one atomic transaction. Record an operation's intended state, perform the filesystem/Git action, and reconcile interrupted work on the next invocation. Archiving must preserve the workstream and session history after a checkout is removed.

## Litegit: feasibility findings

Git-over-HTTP includes ref discovery and `git-upload-pack`/`git-receive-pack` requests. Merely uploading a `.git` directory into object storage does not implement normal clone/fetch/push behavior. [Git HTTP protocol](https://git-scm.com/docs/http-protocol)

Push requests carry old and new object IDs. A receiver validates the uploaded pack and verifies that the old ref still matches before publishing the new ref. Pack negotiation, delta handling, reachability, interrupted transfers, and supported capabilities are real implementation work. Only advertise protocol capabilities that are implemented and tested. [Git pack protocol](https://git-scm.com/docs/gitprotocol-pack)

A candidate design, pending a spike:

- A Worker handles HTTPS routing, repository-scoped authentication, and protocol requests.
- R2 holds immutable objects or packs and associated indexes, isolated by repository namespace.
- A SQLite-backed Durable Object per repository owns mutable refs and repository metadata. Its transactional storage provides a natural point for conditional ref updates. [Durable Object storage](https://developers.cloudflare.com/durable-objects/api/sqlite-storage-api/)

R2 provides strong object consistency, but concurrent writes to one key otherwise resolve by the last completed writer. Its Workers API supports conditional puts. Neither property by itself supplies an atomic transaction over a set of refs plus uploaded objects. [R2 consistency](https://developers.cloudflare.com/r2/reference/consistency/), [conditional operations](https://developers.cloudflare.com/r2/api/workers/workers-api-reference/)

The proposed publication sequence is to persist and validate immutable content first, then conditionally commit refs in the coordinator. A failed ref update can leave unreachable content for later cleanup; a successful ref must never point to unavailable content. Garbage collection must account for in-flight uploads and readers. This is an architectural proposal, not a guarantee already provided by the platform.

A standard Worker cannot simply shell out to native Git: its Node `child_process` module is a non-functional stub. A JavaScript or WebAssembly implementation needs a compatibility and resource spike. [Workers Node compatibility](https://developers.cloudflare.com/workers/runtime-apis/nodejs/)

Current Workers limits include 128 MB per isolate, including WebAssembly memory, and plan-dependent CPU limits. These materially affect pack decoding, compression, and large histories. Avoid buffering complete repositories or packs in memory. Establish supported repository/push sizes from measurements before committing to an all-Workers engine. A Worker gateway with a separate Git execution service is a fallback if the runtime cannot meet the target. [Workers limits](https://developers.cloudflare.com/workers/platform/limits/)

Minimal access control can mean revocable read/write credentials scoped to a repository or namespace, with verification on every transport endpoint. Keep buckets private and avoid treating an unguessable repository URL as authorization. Authentication details and supported Git credential flows remain design decisions.

## Litelist: proposed behavior before storage selection

Keep the product a small ordered task list. Start with stable task IDs, title, status, ordering, optional owner, revision, and links to workstreams or evidence. Manager-facing views should expose progress, blockers, and supporting changes without making generated summaries the source of truth.

Define batch behavior before choosing the backend:

- Submit ordered operations together with an operation ID and expected list revision.
- Apply a bounded batch atomically; reject stale revisions with current state for explicit reconciliation.
- Deduplicate retried requests and return the prior outcome for the same operation ID and payload.
- Reject reuse of an operation ID with a different payload.
- Return affected records and the new revision, avoiding an extra round trip.

These are proposed product semantics. A SQLite-backed Durable Object per list is a candidate for serialized state transitions. D1 is another candidate if broader SQL querying is more important; its batch API executes prepared statements sequentially in a single database call, but that alone does not define application-level revision checks or idempotency. [D1 batch API](https://developers.cloudflare.com/d1/worker-api/d1-database/)

Presentation is a projection of structured records: compact agent output, manager summaries, developer detail, and later a TUI can use the same state. Generated views should retain links to evidence and make updates through the same validated operations.

## Phased plan and exit gates

1. **Current phase: plan and bootstrap only.** Establish private GitHub repositories, preserve the browser spike, place the workspace under the agreed `forkabl` root, add product READMEs and this plan, and prepare a minimal pinned environment. Keep credentials and machine-local database files out of Git. Verify remotes, visibility, local paths, and environment entry. No application handlers, database schema, CLI behavior, cloud resources, or TUI yet.
2. **Limitless first vertical slice, later.** Start one workstream for building Limitless, optionally attach a worktree, launch/register a session, list it, resume it, and archive its checkout while retaining history. Test retries, simultaneous registration, and crash recovery before adding breadth. Use this workflow to build the tool itself.
3. **Litelist first shared slice, later.** Implement the agreed batch/revision/idempotency contract and link tasks to Limitless workstreams. Validate two actors editing concurrently and retries after a lost response. Keep manager visibility derived from shared state.
4. **Litegit feasibility gate, before adopting it.** Against standard Git clients, prove clone, fetch, push, branches/tags, rejection of stale concurrent pushes, truncated uploads, malformed packs, and unauthorized access. Measure representative histories, delta chains, memory, CPU, object requests, and transfer sizes. Use the result to select the Git engine and supported limits. Keep GitHub as the authoritative bootstrap origin until durability, backup/restore, and interoperability are demonstrated.
5. **Presentation and remote continuity, later.** Add on-demand viewer-specific views, then the small prompt-driven TUI. Add MCP when a client benefits from structured tools. Add synchronization only after defining conflict and ownership rules for machine-local versus shared state.

Resolve the provisional R2 name and supported Git feature/size envelope before Litegit implementation, and the identity model before shared-service implementation. Define shared task state versus local workspace/session state before synchronization. These decisions do not block the first local Limitless slice.
