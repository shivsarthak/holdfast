# Configuration

The server is configured with environment variables and is intended to boot with no
configuration for a first run.

| Variable | Default | Description |
| --- | --- | --- |
| `HOLDFAST_PORT` | `8080` | TCP port for the plain HTTP server. |
| `HOLDFAST_DATA_DIR` | `data` | Directory that contains the SQLite database, mirrored Files, Upload state, Trash, and Preview cache. The Docker image defaults this to `/data`. |
| `HOLDFAST_PUBLIC_BASE_URL` | `http://localhost:${HOLDFAST_PORT}` | Canonical browser-facing URL used for absolute Share Link and Upload URLs and secure-cookie decisions. If unset, handlers derive the origin from proxy headers on each request. |
| `HOLDFAST_TRASH_RETENTION` | `720h` | How long soft-deleted Trash items are retained before background purge permanently removes them. Uses Go duration syntax. |
| `HOLDFAST_TRASH_PURGE_INTERVAL` | `1h` | How often the background Trash purge runs. Set to `0s` to disable automatic purge. Uses Go duration syntax. |
| `HOLDFAST_RECONCILE_INTERVAL` | `1h` | How often Reconcile scans for DB/disk drift after the startup scan. Set to `0s` to disable interval scans. Uses Go duration syntax. |

The SQLite database is stored as one file at `${HOLDFAST_DATA_DIR}/holdfast.db`.

## Docker

The image listens on port `8080`, stores all persistent state in `/data`, and runs as the
unprivileged UID/GID `10001`. A named volume works without additional permissions:

```sh
docker run --name holdfast -p 8080:8080 -v holdfast-data:/data \
  -e HOLDFAST_PUBLIC_BASE_URL=https://holdfast.example.com \
  holdfast
```

If you use a bind mount instead, make its directory writable by UID `10001` before
starting the container. Override variables with `docker run -e`; if `HOLDFAST_PORT` changes,
update the container side of the published port as well.

## Reverse Proxy And Public URL

Holdfast serves plain HTTP and expects a reverse proxy to terminate TLS. In production, set
`HOLDFAST_PUBLIC_BASE_URL` to the exact external URL Users open, normally an HTTPS origin
such as `https://holdfast.example.com`. This keeps absolute Share Link URLs correct and
marks session cookies `Secure` even before the proxied request reaches Holdfast.

The proxy must preserve the original host and scheme. An nginx site can use:

```nginx
server {
    listen 443 ssl;
    server_name holdfast.example.com;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Host $host;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

Or with Caddy:

```caddyfile
holdfast.example.com {
    reverse_proxy 127.0.0.1:8080
}
```

Caddy supplies the forwarded host and scheme by default. Do not expose the plain HTTP
port publicly when a proxy is in front of it, and have the proxy replace rather than
append client-provided forwarded host/scheme headers.

## Bare Binary Preview Capabilities

The bare binary always supports image Previews in-process. At startup each Previewer
looks for `ffmpeg` and `pdftoppm` on `PATH`; video and PDF Previews are generated when the
tools exist and fall back to type icons when they do not. Missing tools never prevent the
server or an Upload from succeeding. The primary Docker image installs both tools.
