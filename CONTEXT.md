# Context: Holdfast

A focused, fast, self-hostable file storage service — "Dropbox-simple file storage
you can self-host in minutes, that stays fast even with lots of files."

Primary use case: upload, explore, and share files via link through a web dashboard.
Explicitly NOT in scope for v1: background folder sync, desktop/native clients,
calendar/contacts/groupware, plugin ecosystem, real-time collaborative editing,
server-to-server federation, bulk/folder ZIP download (single-file download only in v1;
a shared folder is browseable and its files download individually), anonymous upload /
"drop box" links, storage-quota enforcement, and share-link expiry/download-limits
(share-link passwords shipped post-v1; see the Share Link glossary entry).

## Stack (decided during planning)

- Backend: Go — shipped as a single static binary (frontend embedded via `embed.FS`) and/or a single Docker image.
- Frontend: Svelte / SvelteKit with shadcn-svelte, built to static assets.
- Datastore: SQLite (embedded, WAL mode, pure-Go driver) — one file under `data/`.
- Distribution: primary is a Docker image bundling ffmpeg + poppler (full previews);
  a bare single binary is a lighter fallback with image-only previews.
- Config: environment variables with sane defaults (zero-config first run on a default
  port + `data/` dir); optional config file. 12-factor / Docker-native.
- Networking: app serves **plain HTTP**; TLS is terminated by an external reverse proxy.
  The app is **proxy-aware** — honors `X-Forwarded-Proto`/`X-Forwarded-Host`, and takes a
  configurable **public base URL** so Share Links render correct absolute `https://` URLs
  and cookies carry `Secure`. No built-in autocert/TLS in v1.

## Glossary

### User
A person with an account. Each User has exactly one private **root folder**; Users
cannot cross-reference each other's files. Two Users may have files with identical
names with no conflict. Accounts are created by an **Admin**; there is no open
registration.

### Admin
The privileged User created during first-run **bootstrap**. Creates and manages other
Users. (Roles beyond admin/user are not modeled in v1.)

### Storage usage
Per-User used-bytes are tracked for **display** (trashed items still count until purged).
There is **no quota enforcement** in v1 — usage is informational only.

### Session
Authentication is username/password (hashed with Argon2id), establishing a server-side
session carried in an HttpOnly, Secure cookie. No external identity provider in v1.

### File
A stored blob of bytes owned by exactly one User, with a stable **file ID**. Has a
name and lives under a Folder. Referenced by ID (not path) so it survives renames/moves.

### Folder
A named container in a User's tree, with a parent (except the root folder). Structure
(names, hierarchy, ownership) is authoritative in the database.

### File operations (v1)
create folder, rename, move, copy, delete (→ Trash), multi-select (for delete/move), and
drag-and-drop upload. rename/move = DB update + mirrored disk op; copy = new blob + new DB
row (no dedup in v1). Favorites/recents/details-panel are deferred.

### Share Link
An anonymous, unlisted capability URL granting **read/download** access to a File or a
Folder — possession of the link is the grant, so the token is long and unguessable.
Points at the stable ID, so it survives renames/moves. The owner can **revoke** it at
any time, and may optionally set a **password**: visitors must enter it before the
link resolves (stored as an Argon2id hash; the owner can change or remove it later,
which locks out anyone unlocked under the old password). Expiry and download limits
are still deferred. No recipient account required; anonymous upload/"drop box" is
out of scope for v1.

### Source of truth
The **database** is authoritative for the file tree. The on-disk directory under
`data/files/<user>/…` mirrors the DB for transparency and backup, and is kept in sync.

### Upload
Files enter the system via **resumable, chunked uploads** (tus protocol). Interrupted
uploads resume from the last good chunk; the server streams chunks to disk and assembles
them. Powers reliable progress/pause/resume in the UI even for large files.

### Trash
Deleting a File/Folder is a **soft delete**: it gets a `deleted_at` timestamp and moves
to the User's trash area, restorable until purged. A background purge permanently removes
items older than a configurable retention window; users can also empty trash manually. A
Share Link to a trashed item reports "unavailable" but works again if the item is restored
before purge.

### Preview / Thumbnail
A generated visual preview cached on disk, produced **asynchronously** after upload and
best-effort (failure never blocks the upload). Images are handled in-process (pure Go);
**video previews use ffmpeg** and **PDF previews use poppler**. These external tools are
bundled in the primary Docker image; the bare binary detects them on `PATH` and degrades
to image-only previews if absent.

### Search
**Filename search only** in v1 — a User searches their own Files/Folders by name
(substring/prefix), backed by SQLite. Full-text/content search is deferred.

### Reconcile (scan)
An automatic hash-based sweep (startup + interval + on-demand) that detects drift
between disk and DB and reconciles it. Checks size+mtime first, hashes only on
difference. The safety net behind the app being the primary writer.
