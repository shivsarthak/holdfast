---
name: Cloud (working name)
description: Warm, flat, bordered file-storage dashboard — one working blue, Instrument Sans UI, JetBrains Mono machine values
colors:
  working-blue: "oklch(0.52 0.15 250)"
  working-blue-dark: "oklch(0.68 0.13 250)"
  warm-concrete: "#f4f4f2"
  ink: "#1d1f24"
  surface-white: "#ffffff"
  putty: "#ebebe8"
  muted-text: "#75787f"
  hairline: "#e2e2de"
  input-stroke: "#d4d4cf"
  blue-wash: "oklch(0.94 0.03 250)"
  blue-wash-ink: "oklch(0.45 0.15 250)"
  destructive: "oklch(0.52 0.15 25)"
  night-bg: "#131519"
  night-surface: "#1c1f24"
  night-ink: "#e8eaed"
typography:
  body:
    fontFamily: "Instrument Sans Variable, sans-serif"
    fontSize: "13.5px"
    fontWeight: 400
    lineHeight: 1.5
  title:
    fontFamily: "Instrument Sans Variable, sans-serif"
    fontSize: "15px"
    fontWeight: 600
  label:
    fontFamily: "Instrument Sans Variable, sans-serif"
    fontSize: "13.5px"
    fontWeight: 500
  machine:
    fontFamily: "JetBrains Mono Variable, ui-monospace, monospace"
    fontSize: "12px"
rounded:
  sm: "6px"
  md: "8px"
  lg: "10px"
  xl: "14px"
spacing:
  base: "0.25rem"
  gutter-mobile: "16px"
  gutter-desktop: "24px"
components:
  button-primary:
    backgroundColor: "{colors.working-blue}"
    textColor: "#ffffff"
    rounded: "{rounded.md}"
  button-secondary:
    backgroundColor: "{colors.putty}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
  card:
    backgroundColor: "{colors.surface-white}"
    textColor: "{colors.ink}"
    rounded: "{rounded.lg}"
  input:
    backgroundColor: "{colors.surface-white}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
---

# Design System: Cloud (working name)

## 1. Overview

**Creative North Star: "The Quiet Workbench"**

A well-organized workshop: warm neutral surfaces, tools at hand, one working blue
marking what's active. The interface is flat, bordered, and honest — structure comes
from 1px hairlines on warm-concrete grey, not from shadows or decoration. Machine
values (file sizes, dates, paths, tokens) are set in JetBrains Mono like labels on
labeled drawers; everything human is Instrument Sans. The tool disappears into the
task: a self-hoster should trust their files are safe and in order within seconds of
opening it.

The system explicitly rejects consumer-cloud gloss (upsell chrome, pastel cards),
over-decorated dashboards (gradients, glassmorphism, hero metrics), and barebones
open-source ugliness. It is dense where power users need density and calm everywhere
else. Familiarity is earned by executing standard file-tool patterns precisely, never
by inventing affordances.

**Key Characteristics:**
- Warm-concrete surfaces separated by hairline borders; white raised panels
- One working blue, used only where work happens (actions, selection, focus, folders)
- Instrument Sans UI text at a compact 13.5px base; JetBrains Mono for machine values
- Flat at rest; shadow only as a response to state (hover lift, overlay)
- Full dark mode ("night shift") via the same token set, toggled with mode-watcher
- Every data surface designs all four states: loading, empty, error, loaded

## 2. Colors

A restrained palette: warm neutrals carry the room, one blue does all the work.

### Primary
- **Working Blue** (oklch(0.52 0.15 250), dark mode oklch(0.68 0.13 250)): primary
  actions, active nav, selection, focus rings, the brand mark, and folder icon chips.
  It marks where work happens — never decoration.
- **Blue Wash** (oklch(0.94 0.03 250)) with **Blue Wash Ink** (oklch(0.45 0.15 250)):
  hover/active emphasis surfaces (sidebar active item, accent chips) — a tint of the
  working blue, not a second color.

### Neutral
- **Warm Concrete** (#f4f4f2): the page background. Warm plaster-grey, not cream.
- **Surface White** (#ffffff): raised panels — cards, dialogs, popovers, sidebar, topbar.
- **Ink** (#1d1f24): primary text on light surfaces.
- **Putty** (#ebebe8): low-emphasis surfaces, secondary buttons, muted backgrounds.
- **Muted Text** (#75787f): secondary/helper text. Borderline at 4.5:1 on Warm
  Concrete — use it on Surface White where possible, and never for body copy.
- **Hairline** (#e2e2de) / **Input Stroke** (#d4d4cf): borders and form strokes. The
  1px hairline is the primary structural device of the whole system.
- **Night set** (#131519 bg / #1c1f24 surface / #e8eaed ink): the dark theme mirrors
  the light roles exactly; components reference semantic tokens and never hand-roll
  `dark:` color overrides.

### Named Rules
**The One Blue Rule.** Working Blue is the only accent. If a second accent seems
needed, the answer is a blue tint (Blue Wash), a neutral, or nothing. Semantic red
(oklch(0.52 0.15 25)) exists solely for destructive actions and errors.

**The Semantic Token Rule.** Colors are referenced only through semantic Tailwind
utilities (`bg-background`, `text-muted-foreground`, `border-border`) backed by the
CSS variables in `src/routes/layout.css`. Raw hex/oklch values in components are
prohibited.

## 3. Typography

**Body Font:** Instrument Sans Variable (with sans-serif fallback)
**Machine Font:** JetBrains Mono Variable (with ui-monospace fallback)

**Character:** One humanist sans carries the entire UI — headings, buttons, labels,
body — at a compact 13.5px base set on the app shell. The mono voice is reserved for
machine values: file sizes, dates, paths, share tokens, storage figures. The pairing
reads as a careful tool, not a document.

### Hierarchy
- **Title** (600, 15px): page titles in the header bar, dialog titles, the brand
  wordmark (700).
- **Body** (400, 13.5px, 1.5): default UI text, file names, descriptions, form values.
- **Label** (500, 13.5px): buttons, nav items, form labels, table headers.
- **Machine** (400, ~12px, JetBrains Mono): sizes, dates, paths, tokens, counts —
  anywhere the value comes from the machine rather than the user.

### Named Rules
**The Mono Ledger Rule.** If the backend computed it (bytes, timestamps, IDs, URLs),
it renders in JetBrains Mono. If a human typed it (file names, usernames), it renders
in Instrument Sans. No exceptions, no display fonts anywhere.

## 4. Elevation

Flat, bordered, honest. Surfaces are flat at rest; the 1px Hairline border does the
structural work that shadows do in other systems. Shadow appears only as a response to
state: a subtle lift on hover (cards translate up 1px with `--shadow-sm`), and soft,
large shadows on true overlays (dialogs, popovers, command palette, transfer tray).
Dark mode deepens shadow opacity but never adds glow.

### Shadow Vocabulary
- **Rest** (none, `border: 1px solid #e2e2de`): all panels, cards, tables at rest.
- **Hover lift** (`box-shadow: 0 1px 3px 0 rgb(0 0 0 / 0.06), 0 1px 2px -1px rgb(0 0 0 / 0.06)` + `-translate-y-px`): interactive tiles (FolderCard, FileCard).
- **Overlay** (`box-shadow: 0 16px 40px rgb(0 0 0 / 0.16)`): dialogs, dropdowns,
  popovers, the command palette, the transfer tray.

### Named Rules
**The Earned Depth Rule.** No shadow without a reason: rest = border only, hover =
small lift, overlay = big soft shadow. Never stack a shadow on a bordered card at rest.

## 5. Components

Components come from shadcn-svelte (configured in `components.json`, generated into
`src/lib/components/ui/`, updated via the CLI) and follow the shadcn-svelte skill rules
(`web/.agents/skills/shadcn-svelte`). App-specific composition lives in
`src/lib/components/app/`. Consistency is the vocabulary: same button shape, same form
controls, same icon set (Lucide) on every screen.

### Buttons
- **Shape:** gently rounded (8px)
- **Primary:** Working Blue fill, white text — one per surface, on the primary action.
- **Secondary/Ghost:** Putty fill or borderless; Ink text.
- **Hover / Focus:** tint shift + visible `ring` focus; loading buttons compose
  `Spinner` + `disabled` (Button has no `loading` prop).
- **Icons in buttons:** `data-icon="inline-start"` / `inline-end`, never sizing classes.
- **Destructive:** red variant, and always behind an `AlertDialog` confirm that states
  what is deleted and that it can't be undone — never fired on a single click.

### Cards / Containers
- **Corner Style:** 10px radius
- **Background:** Surface White on Warm Concrete
- **Shadow Strategy:** border at rest, lift on hover (see Elevation)
- **Border:** 1px Hairline, always
- **Internal Padding:** Tailwind scale, `gap-6 p-4 md:p-6` as the page-content standard

### Inputs / Fields
- **Style:** Surface White, 1px Input Stroke (#d4d4cf), 8px radius
- **Focus:** Working Blue ring
- **Forms:** `Field.FieldGroup` + `Field.Field`; validation sets `data-invalid` on the
  Field and `aria-invalid` on the control
- **Error:** inline message via the Field pattern, destructive color

### Navigation (the shell)
- **Topbar:** full-width 54px Surface White bar — brand mark (Working Blue chip +
  wordmark) left, a dead-center 440px search command field (desktop; drops into flex
  flow below `md`), theme toggle and account avatar right.
- **Sidebar:** 220px below the topbar, Surface White, active item carries Blue Wash +
  Working Blue; storage usage meter and user menu live here.
- **Mobile:** the sidebar gives way to a bottom tab bar (`AppTabbar`); content pads
  `pb-16` to clear it. Responsive behavior is structural, not fluid type.
- **Breadcrumbs** for folder depth; the command palette (`SearchCommand`) is the
  fastest path to any file.

### File Browser (signature component set)
The canonical design language for any surface listing folders/files — reuse
`src/lib/components/app/file-browser/*`, never hand-roll rows:
- **FolderCard** — grid tile: Working Blue icon chip (`bg-primary/10` +
  `text-primary`), name, subtitle, hover lift with reveal chevron. Folders carry the
  blue; files do not.
- **FileCard / FileThumbnail** — 4:3 preview over `name` + mono `type · size` caption;
  backend previews always requested, genuine 404 falls back to the `fileKind` type icon.
- **FileList** — the table view: `overflow-hidden rounded-md border` container,
  `bg-muted/50` sortable header (`aria-sort`), folders grouped first; sort state is
  `$bindable` so one control orders grid and list.
- **TransferTray** — persistent upload tray mounted once at the shell; uploads survive
  navigation, with progress, pause/resume (tus resumable uploads).
- **Menus:** `ItemMenu` (kebab) and `ItemContextMenu` (right-click) share one action
  vocabulary — rename, move (FolderPickerDialog), share (ShareDialog), trash.
- **ViewToggle** — grid/list segmented control, grid default, persisted to localStorage.

### Every data surface (the four states)
- **Loading** — skeletons shaped like the loaded content, never a centered spinner.
- **Empty** — `Empty.Root` with icon, title, one-line description, and a teaching action.
- **Error** — `Empty.Root` "Couldn't load …" with the message and a **Retry** button;
  never toast-only load errors, never fabricated data.
- **Loaded** — the content itself. Mutations report via `toast.success`/`toast.error`
  (svelte-sonner, mounted once).

### Auth & Share surfaces
`/login` and `/setup` share one centered `bg-muted` column layout (logo mark + wordmark
over a Card). The public share page (`/share/[token]`) is app-chrome-free and must hold
up for a stranger: honest states for revoked (404), trashed (410), and error; plain
links for downloads.

## 6. Do's and Don'ts

### Do:
- **Do** reference every color through semantic tokens (`bg-background`,
  `text-muted-foreground`); the variables in `layout.css` are the single source.
- **Do** set machine values (sizes, dates, paths, tokens) in JetBrains Mono.
- **Do** design all four states (loading skeleton, teaching empty, retryable error,
  loaded) for every data surface.
- **Do** confirm destructive actions with `AlertDialog`, stating exactly what is
  deleted and that it can't be undone.
- **Do** use `flex` + `gap-*` for spacing (not `space-*`), the `Table` primitive for
  row lists, and the file-browser components for anything listing files.
- **Do** honor `prefers-reduced-motion` on every animation (the `tile-in` stagger
  already does) and keep transitions in the 150–250ms band.

### Don't:
- **Don't** introduce consumer-cloud upsell chrome — no storage-plan banners or
  "upgrade" nags; this is self-hosted.
- **Don't** build over-decorated dashboards: no gradient heroes, glassmorphism, neon
  chrome, or hero-metric card grids.
- **Don't** invent strange custom controls where a standard affordance exists —
  native-feeling menus, dialogs, and file rows only.
- **Don't** ship barebones unstyled surfaces either; self-hosted must not mean
  unpolished.
- **Don't** smuggle in a different visual identity via one feature — every surface
  stays on the committed token set.
- **Don't** add a second accent color, raw hex values in components, manual `dark:`
  color overrides, display fonts, or shadows on resting bordered surfaces.
- **Don't** use `border-left`/`border-right` stripes as accents, gradient text, or
  toast-only load errors.
