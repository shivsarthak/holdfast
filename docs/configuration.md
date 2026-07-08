# Configuration

The server is configured with environment variables and is intended to boot with no
configuration for a first run.

| Variable | Default | Description |
| --- | --- | --- |
| `CLOUD_PORT` | `8080` | TCP port for the plain HTTP server. |
| `CLOUD_DATA_DIR` | `data` | Directory that contains the SQLite database and future mirrored file data. |
| `CLOUD_PUBLIC_BASE_URL` | `http://localhost:${CLOUD_PORT}` | Public URL used when handlers need an absolute external URL. If this is unset, handlers can derive an origin from proxy headers on each request. |

The SQLite database is stored as one file at `${CLOUD_DATA_DIR}/cloud.db`. The app
serves plain HTTP; deploy TLS at a reverse proxy and pass `X-Forwarded-Proto` and
`X-Forwarded-Host`.
