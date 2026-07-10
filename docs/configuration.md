# Configuration

Holdfast is configured entirely through environment variables and boots with no
configuration for a first run: it listens on port `8080` and writes state to `./data`
(the Docker image defaults the data directory to `/data`).

## Reference

| Variable                        | Default                             | Description                                                                                                                                                                                                              |
| ------------------------------- | ----------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `HOLDFAST_PORT`                 | `8080`                              | TCP port for the plain HTTP server.                                                                                                                                                                                      |
| `HOLDFAST_DATA_DIR`             | `data`                              | Directory containing the SQLite database, mirrored files, upload state, trash, and preview cache. The Docker image sets this to `/data`.                                                                                 |
| `HOLDFAST_PUBLIC_BASE_URL`      | `http://localhost:${HOLDFAST_PORT}` | Canonical browser-facing URL. Used to build absolute share-link and upload URLs and to decide whether session cookies are marked `Secure`. If unset, handlers derive the origin from proxy headers on each request.      |
| `HOLDFAST_TRASH_RETENTION`      | `720h`                              | How long soft-deleted items are retained before the background purge permanently removes them. Go duration syntax (`720h` = 30 days).                                                                                    |
| `HOLDFAST_TRASH_PURGE_INTERVAL` | `1h`                                | How often the background trash purge runs. Set to `0s` to disable automatic purging (manual "empty trash" still works).                                                                                                  |
| `HOLDFAST_RECONCILE_INTERVAL`   | `1h`                                | How often the reconcile scan checks for drift between the database and the disk after the startup scan. Set to `0s` to disable interval scans (the startup scan and the admin on-demand endpoint remain).                |

Durations use [Go duration syntax](https://pkg.go.dev/time#ParseDuration): `30m`,
`1h`, `720h`, and so on.

Example:

```sh
HOLDFAST_PORT=8081 \
HOLDFAST_DATA_DIR=/var/lib/holdfast \
HOLDFAST_PUBLIC_BASE_URL=https://files.example.com \
./holdfast
```

## The public base URL

Holdfast serves plain HTTP and expects a reverse proxy to terminate TLS in production.
Set `HOLDFAST_PUBLIC_BASE_URL` to the exact external URL users open in their browsers —
normally an HTTPS origin such as `https://files.example.com`. This has two effects:

1. Absolute share-link URLs are generated against this origin, so links copied from
   the UI work for recipients.
2. If the URL is `https`, session cookies are always marked `Secure`, even before the
   proxied request reaches Holdfast.

If the variable is unset, Holdfast falls back to deriving the origin from the
`X-Forwarded-Proto` and `X-Forwarded-Host` headers on each request, and from the
request itself when those are absent. Setting it explicitly is recommended for any
non-localhost deployment. See the [deployment guide](deployment.md) for proxy
configuration examples.

## Data directory layout

Given `HOLDFAST_DATA_DIR=data`, the backend maintains:

```text
data/
  holdfast.db           SQLite database (authoritative for the file tree)
  files/<user-id>/      mirrored active file/folder tree
  uploads/<user-id>/    temporary chunk data for in-progress resumable uploads
  trash/<user-id>/      content of soft-deleted files and folders
  previews/<user-id>/   cached preview assets
```

The database is authoritative; the `files/` tree mirrors it for transparency and
backup-friendliness. Direct edits to the disk tree are not the normal write path —
the reconcile scan is the safety net that detects drift and updates database state to
match the disk. See the [architecture guide](architecture.md).

SQLite runs in WAL mode through the pure-Go `modernc.org/sqlite` driver, so no
separate database server or C toolchain is required.

## Preview tool detection

Image previews are generated in-process and always work. At startup, Holdfast looks
for `ffmpeg` (video previews) and `pdftoppm` from poppler (PDF previews) on `PATH`:

- **Docker image** — both tools are installed; all preview types work out of the box.
- **Bare binary** — previews for a format are generated when its tool exists and fall
  back to type icons when it does not. Missing tools never prevent the server from
  starting or an upload from succeeding.
