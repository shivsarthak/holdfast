# Holdfast

**Dropbox-simple file storage you can self-host in minutes — and that stays fast even
with lots of files.**

Holdfast is a self-hosted file storage service that ships as a single Docker image or a
single static binary. Upload, browse, organize, and share files through a fast web
dashboard. No external database, no object store, no cloud dependencies — just SQLite
and a directory on disk.

## Features

- **Web dashboard** — a polished SvelteKit app with grid/list views, drag-and-drop
  upload, multi-select, keyboard navigation, and full dark mode.
- **Resumable uploads** — chunked uploads over the [tus protocol](https://tus.io);
  interrupted transfers resume from the last good chunk, even for very large files.
- **Share links** — anonymous, unguessable capability URLs for any file or folder.
  Recipients need no account; owners can revoke a link at any time.
- **Trash with retention** — deletes are soft; items are restorable until a
  configurable background purge removes them for good.
- **Previews** — thumbnails are generated asynchronously after upload. Images are
  handled in-process; video and PDF previews use `ffmpeg`/`pdftoppm` when available and
  degrade gracefully to type icons when not.
- **Search** — instant filename search across your own files and folders.
- **Multi-user** — an admin bootstraps the instance and creates accounts; every user
  gets a private file tree. No open registration.
- **Self-healing** — the database is authoritative and the on-disk tree mirrors it;
  a background reconcile scan detects and repairs drift between the two.
- **Zero-config first run** — start the binary, open the browser, create the admin
  account. Configuration is optional environment variables.

## Quick start

### Docker (recommended)

```sh
docker build -t holdfast .
docker run --name holdfast -p 8080:8080 -v holdfast-data:/data holdfast
```

Or with Docker Compose, using the [`compose.yaml`](compose.yaml) at the repository
root:

```sh
docker compose up -d
```

Open <http://localhost:8080> and create the admin account. The named volume persists
the database, files, trash, and preview cache across container replacements.

For anything reachable beyond localhost, set the public URL so share links and secure
cookies are correct:

```sh
docker run --name holdfast -p 8080:8080 -v holdfast-data:/data \
  -e HOLDFAST_PUBLIC_BASE_URL=https://files.example.com \
  holdfast
```

### Single binary

Requires Go 1.24+, Node.js 24, and pnpm 10 to build:

```sh
make build
./build/holdfast
```

The binary embeds the frontend and serves everything on `http://localhost:8080`,
writing state to `./data`. Without `ffmpeg`/`pdftoppm` on `PATH` it still runs;
image previews keep working and other formats show type icons.

## Configuration

Holdfast boots with no configuration. Everything is tunable via environment variables:

| Variable                        | Default                    | Description                                     |
| ------------------------------- | -------------------------- | ----------------------------------------------- |
| `HOLDFAST_PORT`                 | `8080`                     | TCP port for the HTTP server.                   |
| `HOLDFAST_DATA_DIR`             | `data`                     | Directory for the database and all file state.  |
| `HOLDFAST_PUBLIC_BASE_URL`      | `http://localhost:${PORT}` | Browser-facing URL for share links and cookies. |
| `HOLDFAST_TRASH_RETENTION`      | `720h`                     | How long trashed items stay before purge.       |
| `HOLDFAST_TRASH_PURGE_INTERVAL` | `1h`                       | How often the trash purge runs (`0s` disables). |
| `HOLDFAST_RECONCILE_INTERVAL`   | `1h`                       | How often reconcile scans run (`0s` disables).  |

See the [configuration guide](docs/configuration.md) for details and the
[deployment guide](docs/deployment.md) for reverse-proxy (TLS), systemd, Docker
Compose, and backup instructions.

## Documentation

| Guide                                    | Contents                                                       |
| ---------------------------------------- | -------------------------------------------------------------- |
| [Configuration](docs/configuration.md)   | Every environment variable, data directory layout.             |
| [Deployment](docs/deployment.md)         | Docker, Compose, systemd, reverse proxies, backups, upgrades.  |
| [Architecture](docs/architecture.md)     | How the pieces fit: DB-as-truth, uploads, previews, reconcile. |
| [HTTP API](docs/api.md)                  | Full endpoint reference and a curl walkthrough.                |
| [Development](docs/development.md)       | Building, testing, and repository layout for contributors.     |
| [Product context](CONTEXT.md)            | Domain glossary and v1 scope.                                  |
| [Frontend](web/README.md)                | The SvelteKit app: dev server, design system, e2e tests.       |

## How it works

The SQLite database is the source of truth for the file and folder tree; the directory
tree under the data directory is a faithful mirror of it. That makes your data
transparent — files sit on disk under their real names, ready for standard backup
tools — while renames, moves, and shares stay instant and consistent because they are
database operations. A background reconcile scan (startup, interval, and on-demand)
detects drift between the two and repairs the database to match reality.

```text
data/
  holdfast.db           SQLite database (authoritative)
  files/<user-id>/      mirrored active file/folder tree
  uploads/<user-id>/    in-progress resumable upload chunks
  trash/<user-id>/      soft-deleted content awaiting purge
  previews/<user-id>/   cached preview images
```

Read more in the [architecture guide](docs/architecture.md).

## Non-goals (v1)

Holdfast deliberately stays small. Out of scope for now: desktop sync clients,
groupware, plugins, real-time collaborative editing, federation, folder ZIP download,
anonymous "drop box" upload links, quota enforcement, and share-link expiry/passwords.
The full scope is recorded in [CONTEXT.md](CONTEXT.md).

## Contributing

Contributions are welcome — see [CONTRIBUTING.md](CONTRIBUTING.md) for how to set up a
development environment, run the test suites, and submit changes. Security issues
should go through [SECURITY.md](SECURITY.md) instead of the public tracker.

## License

[AGPL-3.0](LICENSE). You can use, modify, and self-host Holdfast freely — but if you
run a modified version for others over a network, you must make your modified source
available to them. This keeps improvements to Holdfast open for everyone.
