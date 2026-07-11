# Security Policy

## Reporting a vulnerability

Please do **not** report security vulnerabilities through public GitHub issues.

Instead, email **mail@shivsarthak.com** with:

- a description of the issue and its impact,
- steps to reproduce (a proof of concept helps),
- the version or commit you tested against.

You will receive an acknowledgement within a few days. Please allow a reasonable
window for a fix to be released before disclosing publicly.

## Scope notes

Holdfast's threat model assumes a trusted admin and a TLS-terminating reverse proxy
in front of the plain-HTTP server. Reports are especially welcome for:

- authentication/session flaws (bootstrap, login, cookies),
- share-link token weaknesses or authorization bypasses between users,
- path traversal or escape from a user's data directory,
- upload handling issues (tus protocol, chunk assembly).

Deployment misconfigurations (e.g. exposing the plain HTTP port directly, world-
writable data directories) are documented hardening concerns rather than
vulnerabilities, but docs improvements are always welcome.
