# Holdfast — web frontend

The SvelteKit frontend for Holdfast: a fast, self-hostable file-storage dashboard.
It builds to static assets that are embedded into the Go binary and served from the
same origin in production.

- **Stack:** SvelteKit (Svelte 5 runes) · shadcn-svelte · Tailwind CSS v4 · Lucide
- **Design system:** [`docs/DESIGN.md`](./docs/DESIGN.md) · live reference at `/styleguide`
- **API client:** [`src/lib/api/README.md`](./src/lib/api/README.md)

## Prerequisites

Node.js 24 and pnpm 10. For the dev server and integration tests you also need the
Go backend from the repository root.

## Develop

Run the Go backend (defaults to `:8080`), then start the dev server — it proxies
`/api` and `/healthz` to the backend so the session cookie flows same-origin:

```sh
pnpm install
pnpm dev                       # http://localhost:5173
# point at a non-default backend:
HOLDFAST_BACKEND_ORIGIN=http://localhost:9000 pnpm dev
```

First run: with no admin account yet, every route redirects to `/setup` to create the
initial admin; once one exists, `/setup` steps aside and the app uses `/login`.

## Build

```sh
pnpm build       # static assets in build/
pnpm preview     # serve the production build locally
```

`make build` at the repository root runs this and compiles the output into the Go
binary.

## Quality gates

```sh
pnpm check                 # svelte-check (types)
pnpm lint                  # prettier + eslint
pnpm test:e2e              # Playwright, backend-less shell/routing specs
pnpm test:e2e:integration  # Playwright, full flows against a real Go backend
```

The integration suite (`e2e/*.integration.ts`) builds and runs the Go backend with a
throwaway data directory, so bootstrap → login → upload → share is exercised end to
end. It needs `go` on `PATH`.

## Layout

```text
src/lib/api/              Typed API client (see its README)
src/lib/stores/           Session store (runes)
src/lib/components/ui/    shadcn-svelte components (managed via the CLI)
src/lib/components/app/   Composed app components (topbar, file browser, dialogs)
src/routes/(app)/         Authenticated shell + pages (files, shared, trash, admin)
src/routes/login|setup/   Auth surfaces
src/routes/share/[token]/ Anonymous share-link page
src/routes/styleguide/    Live design-system reference
e2e/                      Playwright specs (*.e2e.ts, *.integration.ts)
```

## Design system

The visual language ("Quiet Workbench": warm neutral surfaces, hairline borders, one
working blue, Instrument Sans + JetBrains Mono) is documented in
[`docs/DESIGN.md`](./docs/DESIGN.md). All tokens live in `src/routes/layout.css`;
`/styleguide` renders the system live. Stay on the committed token set — no
hard-coded colors or one-off spacing.

## Adding shadcn-svelte components

```sh
pnpm dlx shadcn-svelte@latest add <component>
```

Components land in `src/lib/components/ui/` and are managed by the CLI.
