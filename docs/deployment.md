# Deployment

Holdfast ships as a single Docker image (the recommended distribution, with full
preview support) or a single static binary. Both serve plain HTTP; put a
TLS-terminating reverse proxy in front for production.

## Docker

The image listens on port `8080`, stores all persistent state in `/data`, includes
`ffmpeg` and `pdftoppm` for full preview support, and runs as the unprivileged
UID/GID `10001`.

```sh
docker build -t holdfast .
docker run -d --name holdfast \
  -p 8080:8080 \
  -v holdfast-data:/data \
  -e HOLDFAST_PUBLIC_BASE_URL=https://files.example.com \
  holdfast
```

A named volume works without extra permissions. If you use a bind mount instead, make
the host directory writable by UID `10001` before starting the container:

```sh
mkdir -p /srv/holdfast/data
chown 10001:10001 /srv/holdfast/data
```

Override any [configuration variable](configuration.md) with `docker run -e`. If you
change `HOLDFAST_PORT`, update the container side of the published port to match.

### Docker Compose

A ready-to-use [`compose.yaml`](../compose.yaml) ships at the repository root:

```sh
docker compose up -d
```

It builds the image, persists state in a named volume, restarts on failure, and
wires a container healthcheck against `/healthz`. Uncomment
`HOLDFAST_PUBLIC_BASE_URL` in the file for any deployment reachable beyond
localhost.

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

Replace the image or binary and restart. Database migrations are embedded and run
automatically on startup. Downgrading across a migration is not supported — take a
backup before upgrading.

## Verifying an image

`make smoke-docker` builds the image and checks that the frontend is served,
`/healthz` responds, and `ffmpeg`/`pdftoppm` are present.
