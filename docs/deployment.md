# Deployment

Holdfast ships as a single Docker image (the recommended distribution, with full
preview support and the only one published as a release artifact) or a single static
binary you build yourself with `make build`. Both serve plain HTTP; put a
TLS-terminating reverse proxy in front for production.

## Docker

The published image is `ghcr.io/shivsarthak/holdfast`. It listens on port `8080`,
stores all persistent state in `/data`, includes `ffmpeg` and `pdftoppm` for full
preview support, and runs the application as the unprivileged UID/GID `10001`.

```sh
docker run -d --name holdfast \
  -p 8080:8080 \
  -v holdfast-data:/data \
  -e HOLDFAST_PUBLIC_BASE_URL=https://files.example.com \
  ghcr.io/shivsarthak/holdfast:latest
```

Named volumes and bind mounts both work with no extra permission setup. The
container's entrypoint starts as root, fixes ownership of `/data` to UID/GID `10001`
if it isn't already (a one-time step on first boot), then drops privileges before
running Holdfast — so you never need to `chown` a bind-mounted host directory
yourself.

Override any [configuration variable](configuration.md) with `docker run -e`. If you
change `HOLDFAST_PORT`, update the container side of the published port to match.

### Docker Compose

Users do not need to clone the source repository. Download the small deployment bundle
from the latest GitHub Release:

```sh
mkdir holdfast && cd holdfast
curl -LO https://github.com/shivsarthak/holdfast/releases/latest/download/compose.yaml
curl -L https://github.com/shivsarthak/holdfast/releases/latest/download/env.example -o .env
docker compose up -d
```

The Compose file pulls the published image, persists state in a named volume, restarts
on failure, and checks `/healthz`. Edit `.env` to set the public URL and optionally pin
`HOLDFAST_VERSION` to an immutable release such as `v1.2.0`.

### First boot and Admin setup

Open the configured Holdfast URL after the container becomes healthy. A fresh data
directory contains no Users, so Holdfast automatically redirects the first visitor to
the one-time setup screen. Create the initial Admin User and store its credentials in a
password manager. This Admin can create and manage regular Users from the web UI.

Bootstrap closes immediately after the first Admin is created. It cannot be reopened
through the UI to create another Admin, and subsequent unauthenticated visits go to the
normal login screen. If an existing data directory skips setup, it already contains an
Admin; do not delete the database to regain access, because the database is authoritative
for the entire File tree.

### Storing data on the host filesystem

Compose uses the managed `holdfast-data` volume by default. To make the database and
stored Files directly visible on the host, set an absolute bind-mount path in `.env`:

```dotenv
HOLDFAST_DATA_PATH=/srv/holdfast/data
```

Create it before starting Holdfast:

```sh
mkdir -p /srv/holdfast/data
docker compose up -d
```

UID/GID `10001` is the fixed numeric identity of the `holdfast` User inside the image.
Running the application as a non-root User limits the damage if it or a media Preview
tool is compromised. Docker bind mounts preserve host ownership and permissions, so on
first boot the container's entrypoint (running briefly as root, inside the container
only — this needs no `sudo` on the host) `chown`s the mounted directory to `10001:10001`
before dropping to the unprivileged User and starting Holdfast. Later boots skip the
`chown` once ownership already matches.

If you'd rather set ownership yourself ahead of time (e.g. to also apply a narrowly
scoped ACL), that still works — the entrypoint only chowns when ownership doesn't
already match. Do not use `chmod 777`: it allows every local host User to alter the
database and stored Files.

With this configuration, `/srv/holdfast/data` contains `holdfast.db`, `files/`,
`trash/`, `uploads/`, and `previews/`. Keep the database and file tree together when
backing up or restoring the installation.

To convert an existing named-volume installation, stop Holdfast and discover the exact
Compose volume name first:

```sh
docker compose stop
docker volume ls --filter name=holdfast
```

Create the destination as above, then copy from the volume. Replace
`PROJECT_holdfast-data` with the exact name shown by Docker:

```sh
docker run --rm \
  -v PROJECT_holdfast-data:/source:ro \
  -v /srv/holdfast/data:/destination \
  alpine sh -c 'cp -a /source/. /destination/'
```

No manual `chown` is needed afterward — Holdfast's entrypoint fixes ownership of
`/srv/holdfast/data` to `10001:10001` on its next start if it doesn't already match.

Set `HOLDFAST_DATA_PATH`, start the service, and verify Users, Files, Folders, and Share
Links before removing the old volume:

```sh
docker compose up -d
docker compose logs -f holdfast
```

Do not run `docker compose down -v` during this migration; it deletes the managed
volume.

#### Keeping Compose and data together

For a small homelab deployment, it is often convenient to keep the deployment files
and persistent data under one directory:

```text
holdfast/
├── compose.yaml
├── .env
└── data/
```

After downloading `compose.yaml` and `.env`, create the data directory from inside
`holdfast/`:

```sh
mkdir data
```

Set the bind mount to a relative path in `.env`:

```dotenv
HOLDFAST_DATA_PATH=./data
```

Compose resolves this path relative to the directory containing `compose.yaml`. Run
`docker compose up -d` from that directory. Backing up or moving the installation then
means handling the entire `holdfast/` directory together, while still keeping `.env`
private because it may contain deployment-specific settings.

For source development, clone the repository and layer the development override over
the production definition:

```sh
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

## Single binary

Build with `make build` (requires Go 1.24+, Node.js 24, pnpm 10) and copy
`build/holdfast` to the server — the frontend is embedded, so the binary is the whole
deployment. Install `ffmpeg` and `poppler-utils` on the host if you want video and
PDF previews; without them, image previews still work and other formats show type
icons.

### systemd

```ini
[Unit]
Description=Holdfast file storage
After=network-online.target
Wants=network-online.target

[Service]
User=holdfast
Group=holdfast
ExecStart=/usr/local/bin/holdfast
Environment=HOLDFAST_DATA_DIR=/var/lib/holdfast
Environment=HOLDFAST_PUBLIC_BASE_URL=https://files.example.com
StateDirectory=holdfast
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

```sh
useradd --system --home-dir /var/lib/holdfast holdfast
install -d -o holdfast -g holdfast /var/lib/holdfast
systemctl enable --now holdfast
```

## Reverse proxy and TLS

Set `HOLDFAST_PUBLIC_BASE_URL` to the exact HTTPS URL users open, and make the proxy
preserve the original host and scheme. Do not expose the plain HTTP port publicly
once a proxy is in front, and have the proxy **replace** (not append to)
client-provided forwarded headers.

### nginx

```nginx
server {
    listen 443 ssl;
    server_name files.example.com;

    client_max_body_size 0;  # uploads are chunked, but avoid proxy-side limits

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Host $host;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

### Caddy

```caddyfile
files.example.com {
    reverse_proxy 127.0.0.1:8080
}
```

Caddy supplies the forwarded host and scheme (and TLS certificates) by default.

## Health check

`GET /healthz` returns `200` with `{"status":"ok"}` and requires no authentication —
suitable for container health checks, load balancers, and uptime monitors.

## Backups

Everything lives under the data directory (`/data` in Docker):

- `holdfast.db` — the SQLite database, authoritative for the file tree, users,
  sessions, and share links.
- `files/`, `trash/` — actual file content.
- `uploads/`, `previews/` — transient state; safe to exclude, they are rebuilt or
  discarded automatically.

The simplest consistent backup is to stop the server and copy the directory. For
online backups, snapshot the database first (SQLite runs in WAL mode, so use
`sqlite3 holdfast.db ".backup ..."` or a WAL-aware tool such as Litestream), then copy
`files/` and `trash/`. If disk and database drift during a restore, the reconcile
scan detects and repairs it on the next startup.

## Upgrades

Take a backup, then pull and replace the running container:

```sh
docker compose pull
docker compose up -d --remove-orphans
```

Database migrations are embedded and run automatically on startup. To upgrade to a
specific release, change `HOLDFAST_VERSION` in `.env` first. Downgrading across a
migration is not supported.

## Publishing a release

Maintainers publish a release by pushing a semantic version tag:

```sh
git tag v1.2.0
git push origin v1.2.0
```

The release workflow builds `linux/amd64` and `linux/arm64` images, publishes the
version and `latest` tags to GHCR, creates GitHub release notes, and attaches
`compose.yaml` and `.env.example` for installation without a Git clone. The repository
must allow GitHub Actions to write packages and contents. After the first publication,
set the `holdfast` package visibility to **Public** in GitHub's package settings so
users can pull it without registry credentials.

See the [release convention](releases.md) for version selection, prereleases, image
tags, validation, hotfixes, and rollback policy.

## Verifying an image

`make smoke-docker` builds the image and checks that the frontend is served,
`/healthz` responds, and `ffmpeg`/`pdftoppm` are present.
