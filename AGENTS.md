# AGENTS.md

Ground rules for AI coding agents working in this repository.

## Repository context

- Read `CONTEXT.md` before implementing product behavior, and use its vocabulary:
  User, Admin, File, Folder, Share Link, Trash, Reconcile, Upload, Preview.
- Respect the two core decisions documented in `docs/architecture.md`: the database
  is authoritative for the file tree (the on-disk tree is a mirror), and Docker is
  the primary full-preview distribution (the bare binary degrades gracefully).
- Features listed as out of scope in `CONTEXT.md` need an explicit human decision
  before any implementation.

## Implementation rules

- Stay within the task you were given; do not implement adjacent or downstream work.
- Prefer existing repository patterns; keep changes focused and avoid unrelated
  refactors.
- Add focused tests for the behavior being implemented. For backend work, prefer
  observable HTTP behavior tests with temp SQLite and temp data directories
  (see `internal/testutil`).
- Frontend work stays on the design tokens in `web/src/routes/layout.css` and the
  patterns in `web/docs/DESIGN.md`.
- Database schema changes are new numbered files under `internal/db/migrations/`;
  never edit an existing migration.

## Verification

- Backend: `go test ./...`
- Frontend (from `web/`): `pnpm check`, `pnpm lint`, and the Playwright suites when
  relevant.
- If acceptance criteria cannot be satisfied, leave the worktree in a debuggable
  state and explain the blocker instead of forcing a green state.
