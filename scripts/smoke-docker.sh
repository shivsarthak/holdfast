#!/bin/sh
set -eu

image=${HOLDFAST_SMOKE_IMAGE:-holdfast:smoke}
container=

cleanup() {
	if [ -n "$container" ]; then
		docker rm -f "$container" >/dev/null 2>&1 || true
	fi
}
trap cleanup EXIT INT TERM

docker build --tag "$image" .
container=$(docker run --detach --publish 127.0.0.1::8080 "$image")
mapping=$(docker port "$container" 8080/tcp | head -n 1)
port=${mapping##*:}
base_url="http://127.0.0.1:$port"

attempt=0
until health=$(curl --fail --silent --show-error "$base_url/healthz"); do
	attempt=$((attempt + 1))
	if [ "$attempt" -ge 30 ]; then
		docker logs "$container"
		exit 1
	fi
	sleep 1
done

printf '%s' "$health" | grep -q '"status":"ok"'
curl --fail --silent --show-error "$base_url/" | grep -q 'data-sveltekit-preload-data'
docker exec "$container" sh -c 'command -v ffmpeg >/dev/null && command -v pdftoppm >/dev/null'

echo "Docker smoke test passed: frontend, /healthz, ffmpeg, and pdftoppm are available."
