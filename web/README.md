# Holdfast — web

The SvelteKit frontend for Holdfast: a fast, self-hostable file-storage dashboard.
Built to static assets and served by the Go backend in production.

- **Stack:** SvelteKit (Svelte 5 runes) · shadcn-svelte · Tailwind CSS v4 · Lucide
- **Design system:** [`docs/DESIGN.md`](./docs/DESIGN.md) · live reference at `/styleguide`
- **API client:** [`src/lib/api/README.md`](./src/lib/api/README.md)

## Develop

Run the Go backend (defaults to `:8080`), then start the dev server — it proxies
`/api` and `/healthz` to the backend so the session cookie flows same-origin:

```sh
pnpm install
pnpm dev                       # http://localhost:5173
# point at a non-default backend:
HOLDFAST_BACKEND_ORIGIN=http://localhost:9000 pnpm dev
```

First run: with no Admin yet, any route sends you to `/setup` to create the
initial Admin; once one exists, `/setup` steps aside and the app uses `/login`.

## Build

```sh
pnpm build       # static assets in build/
pnpm preview     # serve the production build
```

## Quality gates

```sh
pnpm check                 # svelte-check (types)
pnpm lint                  # prettier + eslint
pnpm test:e2e              # Playwright, backend-less shell/routing specs
pnpm test:e2e:integration  # Playwright, full auth flow against a real Go backend (needs `go` on PATH)
```

The integration suite (`e2e/*.integration.ts`) builds and runs the Go backend
with a throwaway data dir, so bootstrap → login → logout is exercised end to end.

## Layout

```
src/lib/api/             Typed API client
src/lib/stores/          Session store (runes)
src/lib/components/ui/    shadcn-svelte components (managed via the CLI)
src/lib/components/app/   Composed app components (sidebar, header, nav)
src/routes/(app)/         Authenticated shell + pages
src/routes/login|setup/   Auth surfaces
src/routes/styleguide/    Live design-system reference
e2e/                      Playwright specs (*.e2e.ts)
```

## Adding shadcn-svelte components

The [shadcn-svelte skill](./.agents/skills/shadcn-svelte) is installed for agents.

```sh
pnpm dlx shadcn-svelte@latest add <component>
```
