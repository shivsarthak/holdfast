---
target: admin page and the table
total_score: 27
p0_count: 0
p1_count: 1
timestamp: 2026-07-09T13-37-50Z
slug: web-src-routes-app-admin
---

# Design Critique — Admin / Users page + data table

**Method:** dual-agent (A: design review · B: detector + browser). Detector clean; live page reached at localhost:5173/admin.

## Design Health Score

| #         | Heuristic                       | Score     | Key Issue                                                                                 |
| --------- | ------------------------------- | --------- | ----------------------------------------------------------------------------------------- |
| 1         | Visibility of System Status     | 3         | Row count updates silently — no aria-live; sort state not in aria-sort                    |
| 2         | Match System / Real World       | 3         | "Filter users…" implies all fields, but only username filters                             |
| 3         | User Control and Freedom        | 3         | Delete well-guarded, but no undo; disabled admin-delete offers no path                    |
| 4         | Consistency and Standards       | 2         | Role header doesn't sort while Username does; table square-cornered amid rounded surfaces |
| 5         | Error Prevention                | 3         | Good confirm dialog; no client-side 8-char check; both fields flag invalid on any error   |
| 6         | Recognition Rather Than Recall  | 3         | Single-item menu hides the one action behind an extra click                               |
| 7         | Flexibility and Efficiency      | 2         | No keyboard/bulk affordances; role sort coded but unreachable; username-only filter       |
| 8         | Aesthetic and Minimalist Design | 3         | Clean, but dropdown scaffolding (label + separator + 1 item) is decorative overhead       |
| 9         | Error Recovery                  | 2         | Form error attaches to password field regardless of cause, and replaces the 8-char hint   |
| 10        | Help and Documentation          | 3         | Dialog copy genuinely helpful; disabled states unexplained                                |
| **Total** |                                 | **27/40** | Acceptable — solid foundation, real flaws to fix                                          |

## Anti-Patterns Verdict

Mostly not AI-looking — competent restrained shadcn build with thorough state coverage. Two tells: single-item •••​ dropdown (label + separator + 1 "Delete user"), and a disabled destructive item with no explanation on admin rows. Detector `detect.mjs --json "src/routes/(app)/admin"` returned [] (exit 0) — mechanically clean; issues are compositional/behavioral. Stock blue/rounded/Inter NOT flagged (deferred teal/square identity per DESIGN.md).

## What's Working

1. State coverage thorough and shape-matched (loadError+Retry, skeleton, empty, in-table filtered-empty with curly quotes).
2. Destructive action correctly architected — confirmOpen outside dropdown; confirm dialog names user + "can't be undone".
3. Copy respects power user ("no open registration", "can't change it themselves yet").

## Priority Issues

[P1] Form error misattributed, destroys hint — +page.svelte:100–130. Any formError sets aria-invalid on both fields and renders in the password FieldDescription, overwriting the 8-char hint. Fix: attach data-invalid only to offending field, keep hint, use separate Field.FieldError.

[P2] Single-item ••• menu is pure overhead — data-table-actions.svelte:19–47. Collapse to a ghost trash icon-button, or add a real second action (reset password / change role).

[P2] Disabled admin-delete over-reaches, never explains — data-table-actions.svelte:16,39. isAdmin disables delete for EVERY admin (comment says only bootstrap). Gate on bootstrap flag; add tooltip.

[P3] Role sort coded but unreachable; filter username-only — columns.ts:21–24, data-table.svelte:57. Render sort button for Role or drop sortingFn; narrow placeholder or extend filter.

[P3] Square table box amid rounded surfaces — data-table.svelte:70, +page.svelte:164. Add rounded-md overflow-hidden until square identity ships app-wide.

## Persona Red Flags

Alex: role sort dead; no keyboard-first delete; filter username-only; no aria-sort/bulk/pagination.
Sam: row-count no aria-live; Table.Head no aria-sort, chevron-only direction; disabled admin-delete greyed-only; muted text low-contrast vs AAA floor.

## Minor Observations

- Skeleton omits header row → layout shift on load.
- "No users yet" empty state effectively dead (always ≥1 admin).
- Dialog opened via two mechanisms (Dialog.Trigger vs onclick).
- Actions dropdown flush to viewport right edge; watch narrow widths.
- "Add user" button 28px — small for primary action.

## Questions

1. If the menu only holds Delete, why a menu — where are Reset Password / Change Role?
2. Why does the password field turn red on a username error?
3. Silent row count for a SR user — honest status, or calm-over-alarm excusing no feedback?
