# AGENTS.md

## Repository Context

- Read `CONTEXT.md` and `docs/adr/*.md` before implementing product behavior.
- Use the vocabulary from `CONTEXT.md`: User, Admin, File, Folder, Share Link, Trash, Reconcile, Upload, Preview.
- Respect ADR 0001: the database is authoritative for the file tree; the on-disk tree is a mirror.
- Respect ADR 0002: Docker is the primary full-preview distribution; the bare binary degrades gracefully.

## Implementation Rules

- Implement exactly one GitHub issue at a time.
- Stay within the issue acceptance criteria; do not implement blocked or downstream issues.
- Prefer existing repository patterns once code exists.
- Keep changes focused and avoid unrelated refactors.
- Add focused tests for the behavior being implemented.
- For backend work, prefer observable HTTP behavior tests with temp SQLite and temp data directories.
- Do not implement frontend issues while `needs-design-review` is present.

## Git And Harness Rules

- Do not create branches.
- Do not commit, push, close issues, or edit GitHub labels.
- The agent loop harness owns verification, commits, pushes, and issue state changes.
- If acceptance criteria cannot be satisfied, leave the worktree in a debuggable state and explain the blocker.
