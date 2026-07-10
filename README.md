# Holdfast

Holdfast is a self-hostable file storage service distributed as a Docker image or a single
binary. The database is authoritative for the File and Folder tree, and the on-disk tree
under the data directory is a mirror.

## What Works Today

- First-run Admin bootstrap.
- Username/password login with server-side sessions.
- Admin-managed Users. There is no anonymous registration.
- Per-User private root Folder.
- Folder listing and Folder creation.
- Resumable chunked Uploads using the tus protocol.
- File download.
- Rename, move, copy, and delete for Files and Folders.
- Trash listing, restore, empty Trash, and background Trash purge.
- Anonymous read/download Share Links for Files and Folders, with revocation.
- Filename Search for a User's own active Files and Folders.
- Storage usage reporting. Usage is display-only; there is no quota enforcement.
- Preview generation after Upload. Images are handled in-process; video/PDF previews use
  `ffmpeg`/`pdftoppm` when available and otherwise fall back to type icons.
- Reconcile scans that detect DB/disk drift on startup, on an interval, and on demand.

## Prerequisites

Docker is the recommended distribution and has no host dependencies beyond Docker. To
build the bare binary from source, install Go 1.24 or newer, Node.js 24, and pnpm 10.

The Docker image includes `ffmpeg` for video Previews and `pdftoppm` from poppler for PDF
Previews. They are optional when using the bare binary: Holdfast detects them on `PATH` and
degrades to in-process image thumbnails and type icons when they are absent.

SQLite is embedded through the pure-Go `modernc.org/sqlite` driver, so no separate
SQLite server is required.

## Run With Docker

Build and run the primary full-Preview image:

```sh
docker build -t holdfast .
docker run --name holdfast -p 8080:8080 -v holdfast-data:/data holdfast
```

Open `http://localhost:8080`. The named volume persists the SQLite database, mirrored
Files, Upload state, Trash, and cached Previews across container replacements. For a
public deployment, set the public URL explicitly:

```sh
docker run --name holdfast -p 8080:8080 -v holdfast-data:/data \
  -e HOLDFAST_PUBLIC_BASE_URL=https://holdfast.example.com \
  holdfast
```

See [configuration and reverse-proxy deployment](docs/configuration.md) for all variables
and production proxy examples.

## Build And Run The Bare Binary

Build the SvelteKit frontend and compile it into one static Go binary:

```sh
make build
./build/holdfast
```

The resulting binary serves the frontend and API standalone. On a machine without
`ffmpeg` and poppler it still starts normally; image Previews continue to work and other
formats use type icons.

For backend development without rebuilding the frontend:

```sh
go run ./cmd/holdfast
```

By default the server listens on `http://localhost:8080` and writes runtime state to
`./data`.

Run the Go test suite with `go test ./...` or `make test`. Run the full image smoke test,
which checks the frontend, `/healthz`, `ffmpeg`, and `pdftoppm`, with `make smoke-docker`.

Use `./...` for repository-wide Go commands from this directory. Do not use `./..`;
that pattern points at the parent directory (`/Users/shiv/Dev` in this checkout), which
is not a Go package and fails with `no Go files`.

## Configuration

Configuration is via environment variables:

| Variable | Default | Description |
| --- | --- | --- |
| `HOLDFAST_PORT` | `8080` | TCP port for the plain HTTP server. |
| `HOLDFAST_DATA_DIR` | `data` | Directory for `holdfast.db`, mirrored Files, Upload temp files, Trash, and cached previews. |
| `HOLDFAST_PUBLIC_BASE_URL` | `http://localhost:${HOLDFAST_PORT}` | Public base URL used when creating absolute Share Link URLs. |
| `HOLDFAST_TRASH_RETENTION` | `720h` | How long trashed items stay before automatic purge. |
| `HOLDFAST_TRASH_PURGE_INTERVAL` | `1h` | How often automatic Trash purge runs. Set to `0s` to disable. |
| `HOLDFAST_RECONCILE_INTERVAL` | `1h` | How often interval Reconcile runs after startup. Set to `0s` to disable. |

Example:

```sh
HOLDFAST_PORT=8081 \
HOLDFAST_DATA_DIR=/var/lib/holdfast \
HOLDFAST_PUBLIC_BASE_URL=https://holdfast.example.com \
go run ./cmd/holdfast
```

The app serves plain HTTP. Terminate TLS at a reverse proxy in production, forward
`X-Forwarded-Proto` and `X-Forwarded-Host`, and set `HOLDFAST_PUBLIC_BASE_URL` to the URL
Users open in their browsers. HTTPS public URLs cause session cookies to use `Secure`.

## Data Layout

Given `HOLDFAST_DATA_DIR=data`, the backend uses:

```text
data/
  holdfast.db              SQLite database
  files/<user-id>/      mirrored active File/Folder tree
  uploads/<user-id>/    temporary tus Upload data
  trash/<user-id>/      soft-deleted File/Folder content
  previews/<user-id>/   cached Preview assets
```

Treat the database as authoritative. Direct disk edits are not the normal write path;
Reconcile is the safety net that detects drift and updates DB state.

## API Walkthrough

These examples assume the server is running locally:

```sh
BASE=http://localhost:8080
ADMIN_COOKIE=/tmp/holdfast-admin-cookie.txt
USER_COOKIE=/tmp/holdfast-user-cookie.txt
```

Bootstrap the first Admin. This only works once:

```sh
curl -sS -X POST "$BASE/api/bootstrap" \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"correct horse battery staple"}'
```

Log in:

```sh
curl -sS -c "$ADMIN_COOKIE" -X POST "$BASE/api/login" \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"correct horse battery staple"}'
```

Check the current session:

```sh
curl -sS -b "$ADMIN_COOKIE" "$BASE/api/session"
```

Create a User as the Admin. Save the returned `root_folder_id`; it is the User's private
root Folder:

```sh
curl -sS -b "$ADMIN_COOKIE" -X POST "$BASE/api/users" \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"alice password"}'
```

Log in as that User before operating on the User's private File tree:

```sh
curl -sS -c "$USER_COOKIE" -X POST "$BASE/api/login" \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"alice password"}'
```

Create a Folder:

```sh
ROOT_FOLDER_ID=<alice-root-folder-id>

curl -sS -b "$USER_COOKIE" -X POST "$BASE/api/folders/$ROOT_FOLDER_ID/folders" \
  -H 'Content-Type: application/json' \
  -d '{"name":"Projects"}'
```

List a Folder:

```sh
curl -sS -b "$USER_COOKIE" "$BASE/api/folders/$ROOT_FOLDER_ID"
```

Upload a File with tus. The filename and content type are base64-encoded in
`Upload-Metadata`:

```sh
BODY='hello from holdfast'
LEN=$(printf '%s' "$BODY" | wc -c | tr -d ' ')
NAME=$(printf 'hello.txt' | base64)
TYPE=$(printf 'text/plain' | base64)

UPLOAD_URL=$(curl -sS -i -b "$USER_COOKIE" -X POST "$BASE/api/folders/$ROOT_FOLDER_ID/uploads" \
  -H 'Tus-Resumable: 1.0.0' \
  -H "Upload-Length: $LEN" \
  -H "Upload-Metadata: filename $NAME,filetype $TYPE" \
  | awk -F': ' 'tolower($1)=="location" {gsub("\r","",$2); print $2}')

printf '%s' "$BODY" | curl -sS -i -b "$USER_COOKIE" -X PATCH "$UPLOAD_URL" \
  -H 'Tus-Resumable: 1.0.0' \
  -H 'Upload-Offset: 0' \
  -H 'Content-Type: application/offset+octet-stream' \
  --data-binary @-
```

The completed PATCH response includes `Holdfast-File-ID`. Use that ID for File operations:

```sh
FILE_ID=<holdfast-file-id>

curl -sS -b "$USER_COOKIE" "$BASE/api/files/$FILE_ID/download"

curl -sS -b "$USER_COOKIE" -X PATCH "$BASE/api/files/$FILE_ID" \
  -H 'Content-Type: application/json' \
  -d '{"name":"renamed.txt"}'

curl -sS -b "$USER_COOKIE" "$BASE/api/files/$FILE_ID/preview"
```

Create a Share Link:

```sh
curl -sS -b "$USER_COOKIE" -X POST "$BASE/api/files/$FILE_ID/share-links" \
  -H 'Content-Type: application/json' \
  -d '{}'
```

The response includes an anonymous `url`. Anyone with that URL can resolve metadata and
download the File:

```sh
SHARE_URL=<share-link-url>

curl -sS "$SHARE_URL"
curl -sS "$SHARE_URL/download"
```

Trash and restore:

```sh
curl -sS -b "$USER_COOKIE" -X DELETE "$BASE/api/files/$FILE_ID"
curl -sS -b "$USER_COOKIE" "$BASE/api/trash"
curl -sS -b "$USER_COOKIE" -X POST "$BASE/api/trash/files/$FILE_ID/restore"
```

Search and storage usage:

```sh
curl -sS -b "$USER_COOKIE" "$BASE/api/search?q=report"
curl -sS -b "$USER_COOKIE" "$BASE/api/storage-usage"
```

Run Reconcile on demand as an Admin:

```sh
curl -sS -b "$ADMIN_COOKIE" -X POST "$BASE/api/admin/reconcile" \
  -H 'Content-Type: application/json' \
  -d '{}'
```

## Development Notes

- Keep behavior aligned with `CONTEXT.md` and `docs/adr/*.md`.
- Prefer HTTP behavior tests with temp SQLite and temp data directories for backend
  changes.
- The current backend route table is in `internal/server/app.go`.
- Configuration loading is in `internal/config/config.go`.
- Database migrations are embedded from `internal/db/migrations`.
