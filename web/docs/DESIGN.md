# Cloud — Frontend Design System

The visual language and component foundation for the Cloud web app. This document
is the human-reviewable spec for the design language established in the frontend
scaffold (issue #13). A live, interactive version renders at **`/styleguide`**.

## Stack

- **SvelteKit** (Svelte 5, runes) built to static assets via `@sveltejs/adapter-static`
  (SPA, `ssr = false`). The Go backend serves the built bundle in production.
- **shadcn-svelte** components (registry style `luma`, base color `mist`) sourced into
  `src/lib/components/ui`. Configuration lives in `components.json`.
- **Tailwind CSS v4** with design tokens defined as CSS custom properties in
  `src/routes/layout.css`.
- **Lucide** icons (`@lucide/svelte`).

## Design tokens

All colors are OKLCH CSS variables declared for `:root` (light) and `.dark`
(dark), then exposed to Tailwind via `@theme inline`. Reference them through
semantic Tailwind utilities (`bg-background`, `text-muted-foreground`,
`border-border`) — never raw color values, and never manual `dark:` color
overrides.

| Token                        | Role                                           |
| ---------------------------- | ---------------------------------------------- |
| `background` / `foreground`  | Page surface and primary text                  |
| `card` / `card-foreground`   | Raised surfaces (cards, dialogs, popovers)     |
| `primary`                    | Brand teal — primary actions, active nav, logo |
| `secondary`                  | Low-emphasis surfaces and buttons              |
| `muted` / `muted-foreground` | Subtle backgrounds and secondary/helper text   |
| `accent`                     | Hover/active emphasis                          |
| `destructive`                | Destructive actions and error states           |
| `border` / `input` / `ring`  | Hairlines, form borders, focus rings           |
| `sidebar*`                   | Dedicated sidebar palette                      |

### Shape & type

- **Radius:** `--radius: 0rem` — the design is intentionally **square-cornered**.
  The `--radius-*` scale derives from this base, so bumping one variable restyles
  the whole app.
- **Headings:** `Instrument Sans` (`font-heading`).
- **Body / UI:** `Geist` (`font-sans`, the default).
- Both are self-hosted via `@fontsource-variable/*` — no external font requests.

## Layout & shell

The authenticated experience is an app shell in the `(app)` route group:

- **`AppSidebar`** (`$lib/components/app/app-sidebar.svelte`) — collapsible
  (`collapsible="icon"`) sidebar with the brand header, primary navigation, and a
  user menu (username, role badge, sign out) in the footer. On mobile it becomes a
  `Sheet` automatically via `Sidebar.Provider`.
- **`PageHeader`** (`$lib/components/app/page-header.svelte`) — sticky top bar with
  the sidebar trigger, page title, and an optional right-aligned actions slot.
- Navigation is data-driven from `$lib/components/app/nav.ts`; admin-only items are
  filtered by role.

Responsiveness: the sidebar collapses to icons / a sheet on small screens, content
grids collapse from multi-column to single-column at `sm`/`lg` breakpoints, and the
shell uses `min-h-svh` for correct mobile viewport height.

## Component conventions

These follow the shadcn-svelte skill rules (`web/.agents/skills/shadcn-svelte`):

- **Forms** use `Field.FieldGroup` + `Field.Field`; validation sets `data-invalid`
  on the `Field` and `aria-invalid` on the control.
- **Icons in buttons** use `data-icon="inline-start"` / `inline-end`, never sizing
  classes.
- **Loading buttons** compose `Spinner` + `disabled` (Button has no `loading` prop).
- **Toasts** via `svelte-sonner` (`toast.success` / `toast.error`); the `Toaster`
  is mounted once in the root layout.
- **Empty / Skeleton / Badge / Alert / Separator** are used instead of bespoke
  markup for those roles.
- **Spacing** uses `flex` + `gap-*`, not `space-*`.

## Auth surfaces

- **`/login`** — sign-in card; redirects to `?redirect=` target on success.
- **`/setup`** — first-run bootstrap that creates the initial Admin, then signs in.
  Returns to a "setup already complete" state if an Admin exists.
- The `(app)` layout guard (`+layout.ts`) probes `/api/session` and bounces
  unauthenticated visitors to `/login`.

## Where things live

```
src/lib/api/            Typed API client (see README) — client, auth, users, files, library
src/lib/stores/         session.svelte.ts — app-wide session rune
src/lib/components/ui/   shadcn-svelte components (generated; update via CLI)
src/lib/components/app/  App-specific composed components (sidebar, header, nav)
src/routes/(app)/        Authenticated shell + pages (Files, Trash, Users)
src/routes/login|setup/  Unauthenticated auth surfaces
src/routes/styleguide/   Live design-system reference
src/routes/layout.css    Design tokens
```
