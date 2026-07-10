# syntax=docker/dockerfile:1

FROM node:24-bookworm-slim AS frontend
WORKDIR /src/web
RUN corepack enable && corepack prepare pnpm@10.33.0 --activate
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM golang:1.24-bookworm AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /src/web/build ./web/build
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/cloud ./cmd/cloud

FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates ffmpeg poppler-utils \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --system --gid 10001 cloud \
    && useradd --system --uid 10001 --gid cloud --home-dir /data cloud \
    && mkdir -p /data \
    && chown cloud:cloud /data

COPY --from=backend /out/cloud /usr/local/bin/cloud

ENV CLOUD_PORT=8080 \
    CLOUD_DATA_DIR=/data
VOLUME ["/data"]
EXPOSE 8080
USER cloud
ENTRYPOINT ["cloud"]
