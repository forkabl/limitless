# Working on Limitless

## Current scope

This repository is in the planning and environment bootstrap phase. Read README.md and docs/PLAN.md before changing it. Product implementation starts only after an explicit request for the next phase. Do not provision cloud resources or deploy services as part of bootstrap work.

## Workflow

- Treat a workstream as the durable unit. Do not create a worktree for research, planning, or other work that does not need an independent checkout.
- Reuse a suitable worktree when resuming a workstream. For concurrent edits, isolate conflicting checkout state.
- Keep portable configuration in Git. Keep secrets, local database files, caches, and machine-specific session data outside Git.
- Future skills guide workflow decisions. Executable operations own validation, persistence, retries, and recovery. Do not rely on prose alone to enforce state invariants.
- Prefer quality, simplicity, robustness, scalability, and maintainability when making technical decisions.
- Reproduce bugs end to end before fixing them. Fix relevant UI defects and observed lint or test failures; run checks appropriate to the change.
- Never use an em dash. Never add an agent co-author to commits.
- Never manually edit CHANGELOG.md or files marked as generated. Generate lockfiles with their owning tools.

## Repository identity

This is forkabl/limitless, the workspace manager. The previous browser experiment is forkabl/limitless-browser. Do not mix their histories or remotes.
