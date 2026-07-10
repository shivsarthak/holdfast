---
target: file explorer + home page (Files dashboard)
total_score: 31
p0_count: 0
p1_count: 2
timestamp: 2026-07-10T17-31-54Z
slug: src-routes-app-page-svelte
---

Method: dual-agent (A: design-review sub-agent · B: detector/browser sub-agent)

# Critique — Files home page + file explorer (`src/routes/(app)/+page.svelte` + `file-browser/`)

## Design Health Score

| #         | Heuristic                       | Score     | Key Issue                                                                                            |
| --------- | ------------------------------- | --------- | ---------------------------------------------------------------------------------------------------- |
| 1         | Visibility of System Status     | 4         | Only gap: `refresh()` swallows failure silently (`+page.svelte:115-122`)                             |
| 2         | Match System / Real World       | 3         | Root folder is "Home", "My Files", and "Files" depending on surface                                  |
| 3         | User Control and Freedom        | 4         | Trash+Undo, Escape layering, pause/resume/cancel/retry uploads                                       |
| 4         | Consistency and Standards       | 3         | Details-panel actions are bespoke buttons; "Share…" vs "Share link"; sort mechanism differs per view |
| 5         | Error Prevention                | 3         | Good guards (no-op move, folder-into-itself); bulk-trash undo is a transient toast                   |
| 6         | Recognition Rather Than Recall  | 3         | Hover-only checkboxes/kebabs and drag-to-crumb are invisible until discovered                        |
| 7         | Flexibility and Efficiency      | 2         | No shift-click range, no ⌘A, no arrow-key grid nav, no date sort, double-click dead                  |
| 8         | Aesthetic and Minimalist Design | 4         | Minor: "2 selected" rendered three times at once                                                     |
| 9         | Error Recovery                  | 3         | Inline 409 rename errors, Empty+Retry everywhere; raw API messages can leak jargon                   |
| 10        | Help and Documentation          | 2         | No tooltips on icon-only controls; Escape / `/` shortcuts undiscoverable                             |
| **Total** |                                 | **31/40** | **Good — solid foundation, address weak areas**                                                      |

## Anti-Patterns Verdict

**Not slop.** One component vocabulary used consistently, restrained accent (action/selection/state only), four-state discipline that reaches even sub-surfaces (share dialog, folder picker), honest microcopy. No banned patterns: no side-stripes, gradient text, glass, hero metrics, eyebrows, or card-grid filler. Borderline: the multi-selection panel's big-number tile (26px bold count, `+page.svelte:856-860`) flirts with stat-tile styling for information already shown twice. A Linear/Figma-fluent user would trust this UI; where they'd pause is behavioral (click doesn't open files; root folder has three names), not visual.

**Deterministic scan:** static scan of the page, file-browser family, sidebar, header, and layout — **0 findings** (exit 0). Live in-page detector: 3 findings, of which 2 are false positives (sr-only search-dialog title/description flagged as "text overflow" — 1px accessible-hidden boxes). Real signals: **flat type hierarchy** on the page (8 distinct text sizes from 10.5px to 16px, ratio 1.5:1) — corroborates the 10.5–11px metadata legibility concern — and a **`width` layout transition** on the page (sidebar/panel), corroborating the panel reflow issue below.

## Overall Impression

This is a genuinely trustworthy file dashboard: calm states, honest toasts, disciplined color. The single biggest opportunity is behavioral, not visual — a file can't be opened. Everything else (naming drift, keyboard selection, date sort) is the gap between "polished" and "power-tool".

## What's Working

1. **Four-state discipline reaches sub-surfaces.** Share dialog and folder picker each carry their own skeleton / error+Retry / empty / loaded states (`share-dialog.svelte:190-230`, `folder-picker-dialog.svelte:170-215`).
2. **The rename-note diff** (`+page.svelte:260-278`): the UI diffs request vs result and confesses server auto-renames ("'report.pdf' arrived as 'report (1).pdf'") — trust-building at exactly the moment users get suspicious.
3. **Motion respect done properly:** `prefers-reduced-motion` zeroes the panel slide (`+page.svelte:537`), cards use `motion-reduce:animate-none`, and rename pre-selects the basename (`rename-dialog.svelte:45-60`) — a Finder-grade courtesy.

## Priority Issues

1. **[P1] A file cannot be opened or viewed.** Click → details panel; double-click → nothing; only content access is Download — for file kinds the backend already previews (images, PDF, video). **Why:** Drive/Finder-fluent users expect click or double-click to show the file; this breaks the core mental model of a file manager. **Fix:** lightbox/preview as the primary open action, details panel as secondary (`+page.svelte:164-169`, `file-card.svelte`). **Command:** /impeccable shape
2. **[P1] The root folder has three names.** Breadcrumb "Home" (`+page.svelte:481`), sidebar "My Files" (`nav.ts:20`), drop overlay/move-toasts/picker "Files" (`+page.svelte:299,421,443`, `folder-picker-dialog.svelte:66`). **Why:** users move items "to Files" while standing in "Home" inside "My Files" — naming drift at the moment of commitment. **Fix:** one `ROOT_LABEL` constant consumed by all five sites. **Command:** /impeccable clarify
3. **[P2] Details panel animates layout width, causing misclick-grade reflow.** `transition:slide axis:x` on a 280px column shifts the grid and header controls on every select/deselect (`+page.svelte:829-833`); a click during exit animation verifiably landed on the wrong control. Detector independently flagged the width transition. **Fix:** overlay the panel (mobile already does) or animate transform with reserved space. **Command:** /impeccable optimize
4. **[P2] Power-user selection is missing its keyboard half.** No shift-click range, no ⌘A, no arrow-key traversal; multi-select requires hover-revealed 24px checkboxes per tile. **Fix:** shift-click range + ⌘A scoped to the listing (Escape already clears). **Command:** /impeccable harden
5. **[P2] No date column, no date sort.** `FileSortKey = 'name' | 'size'` (`file-list.svelte:19`); details panel shows no created/modified date. "What did I add recently" — the file-dashboard question — is unanswerable. **Fix:** Modified column + sort key (needs API timestamp if absent). **Command:** /impeccable shape

## Persona Red Flags

**Alex (power user):** staggered entrance animation replays on _every_ folder navigation (~520ms worst case, `folder-card.svelte`/`file-card.svelte` enterDelay); no shift-click/⌘A; double-click dead; no date sort; Sort control teleports between a dropdown (grid) and column headers (list), and direction set in one view silently persists in the other.

**Sam (accessibility):** the details panel appears with no focus management or aria-live announcement — select a file with a screen reader and nothing signals a panel with five actions now exists (`+page.svelte:829`; only the bulk bar has `role="status"`). Metadata runs 10.5–11px mono in `muted-foreground` — the detector's flat-type-hierarchy hit points at the same band. Verified good: focus rings, `group-focus-within` checkbox reveal, `aria-sort` on table headers, picker/menu equivalents for every drag gesture.

**Riley (stress tester):** breadcrumbs truncate per-crumb but never collapse middle ancestors — 8+ levels squeeze everything toward zero on one line (`app-header.svelte:60-88`). No virtualization: 5,000 files = 5,000 rows each in its own `ContextMenu.Root`. Zero-byte upload shows a 0% bar (comment says it should be 100%, code returns 0 — `transfer-item.svelte:44-50`). Rapid Duplicate clicks fire unbounded parallel copies. Escape with New-folder dialog open _and_ a selection active clears both (`+page.svelte:188-193` doesn't check that dialog).

## Minor Observations

- Storage meter fills toward "the next power-of-1024 boundary" (`nav-storage.svelte:36-42`) — a bar implies a ceiling; 900GB used would render an alarming ~88%-full bar against a fictional 1TB.
- Details panel omits Duplicate/Copy-to/folder-Download; label drift ("Share link" vs "Share…").
- File-tile kebab uses the app's only `backdrop-blur` — off-vocabulary.
- Disabled-Copy `title` tooltip (`+page.svelte:1035`) is hover-only; keyboard users never learn why it's disabled.
- "Move to Trash" styled destructive-red on three surfaces though deletion is deliberately low-stakes (Trash + Undo) — alarm not calibrated to actual risk.
- Long-filename handling is genuinely solid everywhere (verified live).

## Questions to Consider

1. Should selecting a file (inspection) and entering selection mode (bulk operation) really be one gesture? Finder separates them; this UI fuses click, mode-switch, and panel into a single event.
2. What is this product's word for the user's space — Home, Files, or My Files? The answer anchors the whole IA, not just a label.
3. If Trash makes deletion low-stakes, is red the right color for it?
