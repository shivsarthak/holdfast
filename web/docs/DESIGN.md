# Cloud — Frontend Design System

The visual language and component foundation for the Cloud web app. This document
is the human-reviewable spec for the design language established in the frontend
scaffold (issue #13). A live, interactive version renders at **`/styleguide`**.

## Stack

- **SvelteKit** (Svelte 5, runes) built to static assets via `@sveltejs/adapter-static`
  (SPA, `ssr = false`). The Go backend serves the built bundle in production.
- **shadcn-svelte** components (registry style `nova`, base color `neutral`) sourced into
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

| Token                        | Role                                          |
| ---------------------------- | --------------------------------------------- |
| `background` / `foreground`  | Page surface and primary text                 |
| `card` / `card-foreground`   | Raised surfaces (cards, dialogs, popovers)    |
| `primary`                    | Primary actions, active nav, logo, focus ring |
| `secondary`                  | Low-emphasis surfaces and buttons             |
| `muted` / `muted-foreground` | Subtle backgrounds and secondary/helper text  |
| `accent`                     | Hover/active emphasis                         |
| `destructive`                | Destructive actions and error states          |
| `border` / `input` / `ring`  | Hairlines, form borders, focus rings          |
| `sidebar*`                   | Dedicated sidebar palette                     |

> **Identity — current state vs. intended.** `layout.css` currently ships the
> stock shadcn preset: `--primary` is a **blue** accent, `--radius: 0.375rem`
> (rounded), and `--font-sans` is Inter. The deferred brand identity noted in
> the repo-root [`PRODUCT.md`](../../PRODUCT.md) — a disciplined **teal** accent, **square**
> corners (`--radius: 0rem`), and self-hosted **Geist** (body) + **Instrument
> Sans** (headings) — is the intended target but **not yet wired**. Geist and
> Instrument Sans are installed (`@fontsource-variable/*`) but not imported, and
> `--font-heading` is not yet defined, so the `font-heading` utility currently
> falls back to the default sans. Wiring the identity is a single, isolated
> `layout.css` + font-import change; every page already references the tokens
> semantically, so it restyles the whole app without touching page code.

### Shape & type

- **Radius:** driven by a single `--radius` token; the `--radius-*` scale derives
  from it, so one variable restyles corner rounding app-wide. Ships at `0.375rem`
  today; the intended brand value is `0rem` (square) — see the identity note above.
- **Type:** one sans family carries headings, body, buttons, labels, and data.
  `font-heading` is reserved for headings once Instrument Sans is wired; until
  then it resolves to the default sans, so headings and body share a family.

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
- **Row lists** use the `Table` primitive (`Username`/`Name` + right-aligned
  `Actions` column, `w-0 text-right` on the actions head) — never a hand-rolled
  `<ul>`. Wrap the table in a plain `border` container.
- **Destructive actions** (empty trash, remove user) are confirmed with
  `AlertDialog`, never fired on a single click. The confirm uses a
  `variant="destructive"` `AlertDialog.Action` and states what is deleted and
  that it can't be undone.
- **Spacing** uses `flex` + `gap-*`, not `space-*`.

## Page conventions

Every authenticated page is `PageHeader` (title + optional `actions` snippet) over
a content region: `<div class="flex flex-1 flex-col gap-6 p-4 md:p-6">`. The
`gap-6 p-4 md:p-6` container is the shared standard across Files, Trash, and Users.

Each data surface handles four states with the same vocabulary:

- **Loading** — skeletons shaped like the loaded content (table rows of
  `Skeleton`, not a centered spinner).
- **Empty** — `Empty.Root` with an icon, title, one-line description, and (where
  an action applies) a primary button that teaches the next step.
- **Error** — `Empty.Root` titled "Couldn't load …" with the error message and a
  **Retry** button that re-runs the loader. Never a toast-only load error, and
  never fabricated data (e.g. showing "0 B" when usage failed to load).
- **Loaded** — the `Table`/content itself.

Mutations (restore, create, remove) report via `toast.success` / `toast.error`;
transient failures are toasts, load failures are the inline Error state above.

## File browser

The Files dashboard (`(app)/+page.svelte`) is composed from reusable
`file-browser` components (`$lib/components/app/file-browser/`). **These are the
default design language for any surface that lists folders/files — reuse them
rather than hand-rolling rows.**

- **`FolderCard`** — the canonical grid representation of a Folder: a tile with
  an accent icon chip (`bg-primary/10` + `text-primary` folder glyph), the name,
  a subtitle, and a hover lift (`-translate-y-px` + `shadow-sm`) with a reveal
  chevron. Renders an `<a>` when given `href`, otherwise a `<button>` driven by
  `onclick`. Blue is the **single accent**; folders carry it, files do not.
- **`FileCard`** — the canonical grid File tile: a 4:3 preview area over a
  `name` + `type · size` caption. Clicking downloads.
- **`FileThumbnail`** — the preview area. Requests the backend preview for every
  file (real raster thumbnail when available — images always, video/PDF with
  ffmpeg/poppler — otherwise the backend's rendered type-placeholder); only a
  genuine 404 falls back to the local `fileKind` type icon, so the grid reads as
  one system rather than a mix.
- **`FileList`** — the canonical list/table view. Mirrors the **users table**
  design: `overflow-hidden rounded-md border` container, a `bg-muted/50` header
  with sortable column buttons (`aria-sort`, chevron indicators), folders grouped
  first. Sort state (`sortKey`/`sortDir`) is `$bindable` so one control orders
  both the list and the grid.
- **`ViewToggle`** — grid/list segmented control (grid default, persisted to
  `localStorage`). **`NewFolderDialog`** — the create affordance.
- **`fileKind(contentType)`** — the shared classifier mapping a MIME type to an
  icon + short label (Image, PDF, Archive, …) and a `previewable` flag.

Tiles animate in with a subtle staggered entrance (`tile-in`, `--i` index),
disabled under `prefers-reduced-motion`.

## Auth surfaces

`/login` and `/setup` share one layout so the first two impressions are identical:
a centered `bg-muted` column (`min-h-svh … gap-6 p-6 md:p-10`), the `size-6` logo
mark + "Cloud" wordmark linking home, then a `Card` whose `Card.Header` holds the
title and description. Only the copy and form differ.

- **`/login`** — sign-in card; redirects to `?redirect=` target on success.
- **`/setup`** — first-run bootstrap that creates the initial Admin, then signs in.
  Swaps the card for a "setup already complete" `Alert` (with a link to `/login`)
  when an Admin already exists.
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
