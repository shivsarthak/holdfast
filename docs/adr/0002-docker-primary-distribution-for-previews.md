# Docker image is the primary distribution; it bundles ffmpeg + poppler for previews

## Context

We want rich previews/thumbnails for all common file types — including video and PDF —
to make the dashboard feel premium. Video previews require ffmpeg and PDF previews require
poppler, which are external binaries a pure-Go program cannot replace. This is in tension
with the "single binary, zero-dependency, easy setup" goal.

## Decision

The **Docker image is the recommended, primary distribution**, and it bundles ffmpeg and
poppler so full previews work out of the box with `docker run` — the user installs nothing.
The bare single binary remains a lighter fallback: at startup it detects ffmpeg/poppler on
`PATH` and generates video/PDF previews when present, otherwise degrades gracefully to
in-process image thumbnails plus type icons. All preview generation is asynchronous and
best-effort; a failed preview never blocks an upload.

## Consequences

- "Easy setup" is preserved through Docker (deps baked in), not through the bare binary.
- Preview capability differs by distribution; this is intentional graceful degradation,
  not a bug.
