# Architecture

Holdfast is a single Go process serving both a JSON API and an embedded single-page
frontend, backed by one SQLite database and a mirrored directory tree on disk. This
document explains how the pieces fit together. The domain vocabulary (User, File,
Folder, Share Link, Trash, Reconcile…) is defined in [CONTEXT.md](../CONTEXT.md).

## Process overview

```text
                         ┌──────────────────────────────────────────┐
                         │              holdfast (Go)               │
 browser ── HTTP ──────► │  ┌────────────┐   ┌────────────────────┐ │
 (SPA or API client)     │  │ /api/* mux │──►│ handlers           │ │
                         │  └────────────┘   │  auth · folders    │ │
                         │  ┌────────────┐   │  uploads · trash   │ │
                         │  │ /* embed.FS│   │  share links       │ │
                         │  │ (SPA)      │   │  previews · search │ │
                         │  └────────────┘   └─────────┬──────────┘ │
                         │  background: trash purger,  │            │
                         │  reconciler, previewer      │            │
                         └─────────────────────────────┼────────────┘
                                                       ▼
                                     ┌────────────────────────────┐
                                     │ data dir                   │
                                     │  holdfast.db  (SQLite/WAL) │
                                     │  files/  uploads/          │
                                     │  trash/  previews/         │
                                     └────────────────────────────┘
```

`cmd/holdfast/main.go` loads config from the environment, opens the database (running
embedded migrations), constructs the server, and handles graceful shutdown on
SIGINT/SIGTERM. `internal/server/app.go` holds the full route table and starts the
background workers.

## The database is the truth; the disk is a mirror

The single most important design decision: the SQLite database is
authoritative for the file and folder tree — names, hierarchy, ownership, share
links, trash state. The directory tree under `data/files/<user-id>/` mirrors it.

Why both?

- **Database-first** makes metadata operations (rename, move, list, search, share)
  instant and transactional, and lets files be referenced by stable IDs so share
  links survive renames and moves.
- **The mirror** keeps your data transparent: files sit on disk under their real
  names, readable by standard tools and backup software. Self-hosters never need a
  proprietary export.

Every mutating operation updates the database and performs the corresponding disk
operation. The app is the primary writer; direct disk edits are not the normal write
path.

### Reconcile

Because a mirror can drift (crashes, manual edits, restores), a **reconcile scan**
(`internal/server/reconcile.go`) sweeps each user's tree and repairs database state
to match the disk. It compares size and mtime first and hashes file content only when
those differ, so scans stay cheap. Reconcile runs:

1. on startup,
2. on an interval (`HOLDFAST_RECONCILE_INTERVAL`, default hourly), and
3. on demand via `POST /api/admin/reconcile`.

## Authentication and sessions

Accounts are username/password. Passwords are hashed with **Argon2id**
(`internal/server/auth.go`). Logging in creates a server-side session carried in an
`HttpOnly` cookie (`holdfast_session`); the cookie is marked `Secure` when the public
base URL is HTTPS or the request arrived over HTTPS.

There is no open registration. The first run exposes a one-time **bootstrap**
endpoint that creates the admin; the admin creates all other users. Two roles exist:
`admin` and `user`. Every user gets exactly one private root folder; users cannot see
or reference each other's files.

## Uploads

Files enter through **resumable chunked uploads** implementing the
[tus protocol](https://tus.io) (`internal/server/uploads.go`):

1. `POST /api/folders/{id}/uploads` creates an upload and returns its URL.
2. `PATCH /api/uploads/{id}` appends chunks; `HEAD` reports the current offset so an
   interrupted transfer resumes from the last good byte.
3. On the final chunk, the server assembles the file, creates the database row, moves
   the content into the mirrored tree, and returns the new file's ID in the
   `Holdfast-File-ID` response header.

In-progress chunk data lives under `data/uploads/<user-id>/` and never touches the
active tree until complete.

## Previews

After an upload completes, a preview is generated **asynchronously and best-effort**
(`internal/server/preview.go`) — failure never blocks or fails an upload. Images are
thumbnailed in-process in pure Go. Video previews shell out to `ffmpeg` and PDF
previews to `pdftoppm`, each detected on `PATH` at startup (the Docker image bundles
both; the bare binary degrades to type icons). Generated previews are
cached under `data/previews/<user-id>/`.

## Trash

Deleting is a soft delete: the item gets a `deleted_at` timestamp and its content
moves to `data/trash/<user-id>/`. Items are restorable until purged. A background
purger (`internal/server/trash.go`) permanently removes items older than
`HOLDFAST_TRASH_RETENTION` (default 30 days); users can also empty their trash
manually. A share link pointing at a trashed item reports "unavailable" and works
again if the item is restored before purge.

## Share links

A share link (`internal/server/share_links.go`) is an anonymous capability URL: a
long, unguessable token that grants read/download access to one file or folder.
Possession of the link is the grant — no recipient account. Links point at stable IDs
so they survive renames and moves, and the owner can revoke them at any time. Folder
links allow browsing the subtree and downloading individual files; visitors can never
see above the shared root.

## Frontend

The SvelteKit app (`web/`) builds to static assets that are embedded into the Go
binary with `embed.FS` and served for all non-`/api` routes. In production, SPA and
API share one origin, so the session cookie needs no CORS configuration. During
development, Vite proxies `/api` to a separately-running Go backend — see
[web/README.md](../web/README.md).

## Storage engine

SQLite in WAL mode via the pure-Go `modernc.org/sqlite` driver — no cgo, no external
database server. Schema migrations live in `internal/db/migrations/*.sql`, are
embedded into the binary, and run automatically on startup.

## Code map

```text
cmd/holdfast/         entry point: config, DB open, HTTP server, shutdown
internal/config/      environment configuration and defaults
internal/db/          database open/migrate; embedded migrations/*.sql
internal/server/      one file per domain area, with tests alongside:
  app.go              route table, background worker startup
  auth.go             bootstrap, login, sessions, Argon2id
  folders.go          folder CRUD and listing
  uploads.go          tus resumable uploads
  operations.go       move / copy (with collision auto-rename)
  trash.go            soft delete, restore, background purge
  share_links.go      create / list / revoke / anonymous resolution
  preview.go          async preview generation and caching
  search_usage.go     filename search, storage usage
  reconcile.go        drift detection and repair
  proxy.go            forwarded-header normalization
  frontend.go         embedded SPA handler
internal/testutil/    HTTP test harness (temp SQLite + temp data dir)
web/                  SvelteKit frontend (see web/README.md)
```

The backend test convention is observable HTTP behavior tests against a real handler
with a temporary SQLite database and data directory — see
[development.md](development.md).
