# Product

## Register

product

## Platform

web

## Users

Self-hosters and small teams running their own file storage: homelab operators,
developers, and privacy-minded people comfortable with admin work who value control,
speed, and ownership. The Admin bootstraps the instance and creates accounts; each User
works in a private file tree. They are in a task — uploading, browsing, organizing, and
sharing files — usually on a desktop browser, sometimes on mobile web. A second,
distinct audience is the **anonymous share recipient**: someone with no account who
opens a Share Link to view/download a file or browse a shared folder. For them, the
share page is the entire product.

## Product Purpose

"Dropbox-simple file storage you can self-host in minutes, that stays fast even with
lots of files." Upload, explore, and share files via link through a web dashboard.
Success = the tool disappears into the task: fast lists, obvious affordances, reliable
resumable uploads, and share links a recipient trusts enough to click and download
from. It should feel like durable infrastructure that happens to be well-crafted.

## Brand Personality

Calm, sturdy, understated. The identity is committed and shipping (the "Quiet
Workbench" language in DESIGN.md): warm-concrete neutral surfaces separated by 1px
hairline borders, a single working blue reserved for where work happens, Instrument
Sans for UI text with JetBrains Mono for machine values (sizes, dates, paths), and a
full dark mode. Craft is visible in restraint, not decoration. Familiarity is the
feature: components should read like the best-in-class file tools (Dropbox, Google
Drive, Linear-grade polish) without novelty for its own sake, while the warm surfaces
and mono details keep it from being a Big-Tech clone.

## Anti-references

- Consumer-holdfast upsell chrome (storage-plan banners, "upgrade" nags) — this is self-hosted.
- Over-decorated dashboards: gradient heroes, glassmorphism, neon "futuristic" chrome,
  hero-metric card grids.
- Strange custom controls where a standard affordance exists (native-feeling menus,
  dialogs, and file rows only).
- Barebones unstyled open-source tooling: raw tables, default fonts, "it works, ship
  it" ugliness. Self-hosted must not mean unpolished.
- A different visual identity smuggled in via one feature — every surface stays on the
  committed token set in `web/src/routes/layout.css`.

## Design Principles

1. **Earned familiarity** — standard patterns, executed precisely; no invented affordances.
2. **The database is the truth** — UI always reflects server state; optimistic updates
   reconcile or roll back visibly.
3. **Every state designed** — loading (skeletons), empty (teaching), error, revoked/
   unavailable are first-class screens, not afterthoughts.
4. **Anonymous surfaces earn trust** — the public share page must look credible and safe
   to a stranger with zero context.
5. **Fast over fancy** — motion conveys state in 150–250 ms; nothing blocks the task.

## Accessibility & Inclusion

Target WCAG 2.1 AA: ≥4.5:1 body-text contrast, full keyboard paths for all file
operations and dialogs, visible focus (the `ring` token), `prefers-reduced-motion`
alternatives for every animation, accessible names on icon-only controls, and never
color alone to convey state. Share pages must work without JavaScript-heavy
interaction patterns where feasible (plain links for downloads).
