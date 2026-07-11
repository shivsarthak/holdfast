# Release convention

Holdfast uses [Semantic Versioning](https://semver.org/) with immutable, `v`-prefixed
Git tags. Releases are cut directly from a tested commit on `main`; the project does
not maintain release branches.

## Choosing a version

Until the public API and operational behavior are declared stable, use `v0.x.y`:

- **Patch** (`v0.4.1`) — bug fixes, security fixes, documentation, and dependency
  updates that do not intentionally change behavior.
- **Minor** (`v0.5.0`) — new features, configuration options, migrations, or an
  intentional compatibility change during the `0.x` period.

After `v1.0.0`, follow normal SemVer:

- **Patch** (`v1.2.4`) — backward-compatible fixes and security updates.
- **Minor** (`v1.3.0`) — backward-compatible features.
- **Major** (`v2.0.0`) — changes that require user action or break compatibility.

Database migrations do not automatically require a major version, but the release
notes must call out backup requirements, irreversible migrations, and any minimum
version users must pass through.

## Stable releases and prereleases

A stable tag has exactly three numeric components:

```text
v0.5.0
v1.2.3
```

Use release candidates when a change needs homelab validation before becoming stable:

```text
v0.5.0-rc.1
v0.5.0-rc.2
```

Increment the candidate number for every new build. Never reuse or move a published
tag. A release candidate is promoted by creating the final stable tag on the approved
commit; do not rename the prerelease tag.

Prereleases are marked as such on GitHub and never update the `latest` container tag.

## Container tags

For stable `v1.2.3`, the release workflow publishes:

```text
ghcr.io/shivsarthak/holdfast:v1.2.3
ghcr.io/shivsarthak/holdfast:1.2.3
ghcr.io/shivsarthak/holdfast:1.2
ghcr.io/shivsarthak/holdfast:latest
```

For `v1.3.0-rc.1`, it publishes the exact prerelease tags but leaves `latest`
unchanged. Production deployments should pin `HOLDFAST_VERSION=v1.2.3` for
reproducibility. Users who deliberately want automatic stable updates may use
`HOLDFAST_VERSION=latest`.

## Release checklist

1. Make sure `main` is clean, current, and contains only the intended changes.
2. Run the Go, frontend, browser integration, and Docker smoke tests appropriate to
   the release.
3. Review migrations and document backup or compatibility requirements.
4. Choose the version using the rules above.
5. Create an annotated tag and push it:

   ```sh
   git switch main
   git pull --ff-only
   git tag -a v0.5.0 -m "Holdfast v0.5.0"
   git push origin v0.5.0
   ```

6. Confirm the GitHub Actions release workflow succeeds for both `linux/amd64` and
   `linux/arm64`.
7. Confirm the GitHub Release contains `compose.yaml` and `.env.example` and that the
   GHCR package is publicly pullable.
8. Test a fresh installation and an upgrade using the published, version-pinned image.
9. Edit the generated release notes where necessary, emphasizing user-visible changes,
   upgrade instructions, migrations, security fixes, and known issues.

## Hotfixes and failed releases

Fix a bad stable release with a new patch version. Do not replace its image or move its
tag. If a workflow fails before publishing all artifacts, rerunning the workflow for the
same commit is allowed; artifact contents must still correspond to that immutable tag.

If users must roll back, they can restore their pre-upgrade data backup and set
`HOLDFAST_VERSION` to the previous tag. Running older code against a database that has
already received newer migrations is unsupported.
