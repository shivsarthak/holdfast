# Development

## Prerequisites

- **Go 1.24+** — backend and tests. SQLite is embedded via the pure-Go
  `modernc.org/sqlite` driver, so no cgo or C toolchain is needed.
- **Node.js 24 and pnpm 10** — frontend build and tooling.
- **ffmpeg / poppler-utils** *(optional)* — video and PDF preview generation when
  running the backend locally; everything else works without them.
- **Docker** *(optional)* — building the distribution image and running the smoke test.

## Repository layout

```text
cmd/holdfast/         backend entry point
internal/config/      environment configuration
internal/db/          database open/migrate + embedded SQL migrations
internal/server/      HTTP handlers, one file per domain area, tests alongside
internal/testutil/    shared HTTP test harness (temp SQLite + temp data dir)
web/                  SvelteKit frontend (own README and docs)
docs/                 documentation
scripts/              build and automation scripts
CONTEXT.md            domain glossary and v1 scope — read before changing behavior
AGENTS.md             rules for AI coding agents working in this repo
```

## Backend

Run the API server with the last-built frontend (or none):

```sh
go run ./cmd/holdfast
```

It listens on `http://localhost:8080` and writes state to `./data`. Point it at a
throwaway directory or port via environment variables:

```sh
HOLDFAST_PORT=8081 HOLDFAST_DATA_DIR=/tmp/holdfast-dev go run ./cmd/holdfast
```

Run the test suite:

```sh
go test ./...        # or: make test
```

> Use `./...` (three dots) for repository-wide Go commands. `./..` points at the
> parent directory and fails with `no Go files`.

The backend testing convention is **observable HTTP behavior tests**: construct the
real handler with a temporary SQLite database and temporary data directory
(`internal/testutil`), make requests, and assert on responses and resulting state.
Prefer this over unit-testing internals.

## Frontend

The frontend has its own workflow documented in [web/README.md](../web/README.md).
The short version — run the Go backend, then:

```sh
cd web
pnpm install
pnpm dev        # http://localhost:5173, proxies /api to the backend
```

Quality gates:

```sh
pnpm check                 # svelte-check (types)
pnpm lint                  # prettier + eslint
pnpm test:e2e              # Playwright, backend-less shell/routing specs
pnpm test:e2e:integration  # Playwright against a real Go backend
```

## Full build

`make build` installs frontend dependencies, builds the static assets, and compiles
them into a single Go binary at `build/holdfast`:

```sh
make build
./build/holdfast
```

Build and smoke-test the Docker image (frontend served, `/healthz`, `ffmpeg`,
`pdftoppm`):

```sh
make smoke-docker
```

## Continuous integration

Every push to a branch and every pull request runs `.github/workflows/ci.yml`. The
workflow cancels an older in-progress run when a newer commit arrives on the same
branch and checks four independent areas:

- Go tests across the repository.
- Svelte diagnostics, TypeScript checks, formatting, lint, and frontend unit tests.
- Backend-less Chromium E2E tests for the application shell and signed-out routes.
- A complete Docker image build after the backend and frontend jobs pass.

Failed browser runs retain their Playwright report for seven days. The full-stack
Playwright integration suite and Docker runtime smoke test remain explicit local or
release checks because they are slower and exercise shared mutable state:

```sh
cd web && pnpm test:e2e:integration
make smoke-docker
```

Repository settings should require the four CI jobs before merging into `main`.

## Conventions

- **Vocabulary and scope** — [CONTEXT.md](../CONTEXT.md) defines the domain terms
  (User, File, Folder, Share Link, Trash, Reconcile, Upload, Preview) and what is
  deliberately out of scope for v1. Use its vocabulary in code and docs.
- **Core decisions** — the database is the source of truth and the disk tree is a
  mirror; Docker is the primary full-preview distribution. Both are explained in the
  [architecture guide](architecture.md) — discuss in an issue before revisiting one.
- **Route table** — all backend routes are registered in one place,
  `internal/server/app.go`.
- **Migrations** — add a new numbered file under `internal/db/migrations/`; they are
  embedded and applied automatically on startup. Never edit an existing migration.
- **Design system** — frontend visual language is documented in
  [web/docs/DESIGN.md](../web/docs/DESIGN.md) with a live reference at `/styleguide`.

## AI coding agents

[AGENTS.md](../AGENTS.md) holds the ground rules for AI coding agents working in
this repository. Human contributors can ignore it.
