---
target: all pages — consistency vs login
total_score: 24
p0_count: 2
p1_count: 2
timestamp: 2026-07-09T11-27-44Z
slug: src-routes-all-pages-consistency
---

Method: dual-agent (A: a8e09f816ffc93277 · B: a902eed2c0512567a)

# Critique — All pages, consistency vs `/login`

## Design Health Score

| #         | Heuristic                       | Score     | Key Issue                                                                                                                                                |
| --------- | ------------------------------- | --------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1         | Visibility of System Status     | 3         | Good spinners/skeletons, but Files shows "0 B" on API failure (fabricated status); Trash load error is toast-only/ephemeral.                             |
| 2         | Match System / Real World       | 3         | Plain, honest language; "install" is mild sysadmin jargon that fits the self-host audience.                                                              |
| 3         | User Control and Freedom        | 3         | Trash restore is good; but "Empty trash" and per-user "Remove" have no confirmation for irreversible actions.                                            |
| 4         | Consistency and Standards       | 1         | Divergent auth screens; 3 gap values; 2 list primitives (ul vs Table); 3 empty-state treatments; 3 error patterns; tokens don't match documented system. |
| 5         | Error Prevention                | 2         | No confirm on Empty trash / Remove user; no password min-length hint on setup or add-user.                                                               |
| 6         | Recognition Rather Than Recall  | 3         | Icons paired with labels throughout.                                                                                                                     |
| 7         | Flexibility and Efficiency      | 2         | No keyboard shortcuts; no bulk actions in Trash; Files primary actions are disabled (foundation slice).                                                  |
| 8         | Aesthetic and Minimalist Design | 3         | Clean and uncluttered; undermined by unthemed stock look + shadow scale vs "restraint" brief.                                                            |
| 9         | Error Recovery                  | 2         | Users page nails it (inline Empty + Retry); Trash and Files don't.                                                                                       |
| 10        | Help and Documentation          | 2         | Honest inline microcopy, but no first-run guidance beyond the setup line.                                                                                |
| **Total** |                                 | **24/40** | **Acceptable — dragged entirely by Consistency (1/4), which is the brief's primary lens.**                                                               |

## Anti-Patterns Verdict

**Deterministic scan:** `detect.mjs --json src/routes` → `[]`. Zero slop patterns, zero false positives. The markup discipline is clean.

**LLM assessment:** Not slop in intent — real component discipline (shared PageHeader, correct shadcn Field/Empty/Table usage, honest microcopy). But it currently _reads_ as an unfinished template: the documented identity (teal / square / Instrument+Geist) is not rendering, and pages diverge on every secondary decision.

**Browser evidence (login + setup, live at :5173):** setup's logo mark measures 40×40 vs login's 24×24 (~67% larger); setup is icon-only, login pairs the mark with a "Cloud" wordmark; setup's title is an `<h1>` above the card, login's is a `div` CardTitle inside the card. No horizontal overflow at 390px on either. Login has no semantic `<h1>` at all (title is a div). Inputs lack `name` attributes on both.

## The verified P0 the brief sits on top of

`layout.css` ships the stock shadcn **blue** preset, not the documented Cloud system:

- `--radius: 0.375rem` — rounded, but DESIGN.md specifies square `0rem`.
- `--primary: oklch(0.6231 0.1880 259.8145)` — hue 259 is **blue/indigo, not teal**.
- `--font-sans: Inter`; `--font-heading` is **never defined** and not exposed in `@theme inline`, so every `font-heading` utility silently no-ops.
- Geist + Instrument Sans are installed in package.json but **never imported** and never wired into tokens.

So the reference standard itself isn't rendering in its intended identity. All pages share this, so they're mutually consistent on tokens — but consistent with the wrong system.

## What's Working

1. **PageHeader is the model of consistency** — sticky, backdrop-blur, title + actions snippet, uniform `size="sm"` + `data-icon` convention across all three app pages.
2. **Honest, calm microcopy fits the brand** — "There is no open registration — only Admins can add users"; "Deleted files and folders will appear here." No hype, no dark patterns.
3. **The Users page is the quality high-water mark** — Table primitive, inline error Empty + Retry, role Badge, aria-label on icon buttons, skeleton rows. Levels the bar for the others.

## Priority Issues

**[P0] The documented identity isn't wired.** tokens ship stock shadcn blue/rounded/Inter; `--font-heading` undefined; Geist/Instrument installed but unimported. Fix: set `--radius:0rem`, swap primary/ring/sidebar-primary to teal OKLCH, import Geist+Instrument fontsource CSS, define `--font-heading` and expose it in `@theme inline`, decide on flattening shadows. Command: `/impeccable typeset` + `/impeccable colorize` (or a direct token pass).

**[P0] Setup diverges from Login.** First two impressions disagree on background opacity (`bg-muted` vs `bg-muted/40`), root element (`div` vs `main`), padding (`p-6 md:p-10` vs `p-6`), logo size (size-6/icon-4 vs size-10/icon-5), and title placement (inside Card.Header vs an h1 above a header-less card whose top padding is faked with `pt-6`). Fix: rebuild setup on the login pattern; keep the 409 Alert (it's genuinely better handling). Command: `/impeccable polish`.

**[P1] Three app pages solve the same problems three ways.** List vocabulary (Trash `<ul divide-y>` vs Users `<Table>`); container gap (`gap-6`/`gap-2`/`gap-4`); empty state (Empty-in-Card vs bare Empty vs none on Users); error handling (Files silent "0 B" vs Trash toast-only vs Users inline Empty+Retry); skeleton heights. Fix: adopt Table for Trash, standardize gap-6, make every page use the Users error pattern, give Users a real empty state. Command: `/impeccable polish`.

**[P1] Irreversible destructive actions have no confirmation.** "Empty trash" and "Remove {user}" fire on a single click; both are permanent. Fix: wrap in an AlertDialog confirm. Command: `/impeccable harden`.

**[P2] Files presents fabricated data on failure.** A caught `storageUsage()` error renders `formatBytes(0)` → "0 B" as if real. Fix: track a load-error state, render an em-dash + inline error, mirror the Users Retry pattern. Command: `/impeccable harden`.

**[P3] Long-value + password guards.** Unbounded `font-medium` username cell can break the Users table; setup/add-user accept any password with no min-length hint. Fix: truncate/max-w the cell; add a FieldDescription password hint.

## Persona Red Flags

**Alex (power user):** No keyboard shortcuts anywhere; Trash has no bulk restore; "Empty trash" fires with no confirm — fast clicking = irreversible data loss.

**Sam (accessibility):** Login has no semantic heading (`<h1>` absent, title is a div); destructive Remove is icon-only red with no confirm and no undo; Trash's toast-only error is easy for AT to miss; `--font-heading` no-op makes heading weight/contrast tuning unpredictable.

**Riley (stress-tester):** Files "0 B" on error is a silent-wrong-data trap; long usernames aren't truncated in the Users table; Empty-trash/Remove with no confirm is the obvious destructive-path exploit.

## Minor Observations

- Inputs lack `name` attributes (hurts autofill / no-JS submit); login's auto-generated `-c1` id suffixes leak into the DOM.
- The one login footer link uses muted-gray (underline-only) rather than an accent affordance.
- Shadow scale on cards contradicts the "restraint, understated" brief.

## Questions to Consider

- Should the token/identity fix (teal/square/fonts) be part of this pass, or tracked separately since all pages already share it?
- Is the Users page the intended quality bar to level Trash and Files up to?
- Should destructive actions get a shared confirm pattern now, before more file operations land?
