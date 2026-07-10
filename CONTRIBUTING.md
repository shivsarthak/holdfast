# Contributing to Holdfast

Thanks for your interest in improving Holdfast! This document covers the practical
side of contributing; the [development guide](docs/development.md) covers building
and testing in detail.

## Before you start

- **Read [CONTEXT.md](CONTEXT.md).** It defines the domain vocabulary (User, File,
  Folder, Share Link, Trash, Reconcile, Upload, Preview) and — just as important —
  what is deliberately **out of scope** for v1. Features on the non-goals list
  (sync clients, quotas, share-link expiry, …) need a discussion issue before any
  code.
- **Skim the [architecture guide](docs/architecture.md).** Two decisions shape
  almost everything: the database is authoritative and the disk tree is a mirror,
  and Docker is the primary full-preview distribution.
- For anything beyond a small fix, **open an issue first** so we can agree on the
  approach before you invest time.

## Setting up

```sh
git clone https://github.com/shivsarthak/holdfast.git
cd holdfast
go test ./...                # backend suite (Go 1.24+)
cd web && pnpm install && pnpm check   # frontend (Node 24, pnpm 10)
```

See [docs/development.md](docs/development.md) for running the backend and the
frontend dev server together.

## Making changes

- Keep changes focused; avoid drive-by refactors in the same PR.
- Follow existing patterns — one file per domain area in `internal/server/`, tests
  alongside the code they cover.
- **Backend:** prefer observable HTTP behavior tests using the harness in
  `internal/testutil` (real handler, temp SQLite, temp data dir) over unit tests of
  internals. New behavior needs new tests.
- **Database:** schema changes are new numbered files in `internal/db/migrations/`;
  never edit an existing migration.
- **Frontend:** stay on the design tokens in `web/src/routes/layout.css` and the
  patterns in [web/docs/DESIGN.md](web/docs/DESIGN.md). Wire types in
  `web/src/lib/api/types.ts` must mirror backend JSON exactly.

## Checks to run before a PR

```sh
go test ./...            # backend
cd web
pnpm check               # types
pnpm lint                # prettier + eslint
pnpm test:e2e            # Playwright shell specs
```

Run `pnpm test:e2e:integration` too when your change touches auth, uploads, or
anything spanning frontend and backend.

## Pull requests

- Small, reviewable PRs beat big ones. One logical change per PR.
- Describe **what** changed and **why**; link the issue it addresses.
- CI must be green; keep the diff free of unrelated formatting churn.

## Reporting bugs

Open a GitHub issue with reproduction steps, expected vs. actual behavior, and your
environment (Docker or bare binary, OS, browser). For anything security-sensitive,
follow [SECURITY.md](SECURITY.md) instead of filing a public issue.

## License

By contributing, you agree that your contributions are licensed under the project's
[AGPL-3.0 license](LICENSE).
