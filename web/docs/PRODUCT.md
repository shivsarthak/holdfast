# Product

## Register

product

## Platform

web

## Users

Technical **self-hosters** — homelab operators, developers, and privacy-minded
individuals who run Cloud on their own server or NAS to store personal files.
They are comfortable with admin work (creating users, managing roles) and value
**control, speed, and ownership** over hand-holding. Their context: signing in
to find, upload, organize, or clean up files on infrastructure they run
themselves. An Admin role exists (user management), but the everyday surface is
file browsing and management, and it must stay uncluttered even for power users.

## Product Purpose

Cloud is a **fast, self-hostable file-storage dashboard** — the frontend to a Go
backend the user runs themselves. It exists so that people who don't want their
files on a Big-Tech cloud can have a clean, trustworthy, genuinely well-crafted
home for them. Success looks like: a self-hoster opens Cloud, immediately trusts
that their files are safe and in order, finds what they need without friction,
and never once wishes they'd used Dropbox instead. The tool should feel like
durable infrastructure that happens to be beautiful.

## Brand Personality

**Sturdy, honest, understated.** Calm and trustworthy above all — the interface
reassures rather than alarms, states are always clear, nothing is flashy and
everything is dependable. It is "design-forward" in the sense that craft is
visible in *restraint*, not decoration: precise square-cornered geometry, a
disciplined teal accent, self-hosted fonts, no gloss. Voice is plain, direct,
and technically literate — it respects that the user runs their own infra. It's
*your* cloud: the tone carries quiet ownership and privacy, never corporate
polish for its own sake.

## Anti-references

- **Consumer Big-Tech cloud** (Google Drive / Dropbox / iCloud): no rounded
  pastel cards, playful blobs, or marketing-y consumer gloss. This is the thing
  users are self-hosting *away from*.
- **Crypto / AI dark-glass**: no glassmorphism, neon gradients, glowing accents,
  or over-produced "futuristic" chrome.
- **Barebones / unstyled open-source tool**: no raw HTML tables, default fonts,
  or "it works, ship it" ugliness. Self-hosted must not mean unpolished — craft
  is the whole point of differentiation.
- (Implied) Enterprise-SaaS heaviness: avoid hero-metric dashboards, navy
  gradients, and cluttered admin-panel density.

## Design Principles

- **Restraint is the craft.** Personality shows through precision — square
  corners, one accent, disciplined spacing — not through decoration. If an
  element isn't earning its place, remove it.
- **Calm over alarm.** Every state (loading, empty, error, destructive) should
  read as under control. Reassure the user their files are safe; never
  manufacture urgency.
- **Trust through clarity.** State is always visible and honest — what's
  selected, what's syncing, what's in the trash, who has access. No ambiguity
  about where a file is or what an action will do.
- **Respect the power user.** Users are technical; favor speed, keyboard access,
  and density-when-needed over hand-holding. Don't dumb it down, but don't
  clutter the common path either.
- **Own it, quietly.** This is the user's own cloud on their own hardware. Lean
  into ownership and privacy as the emotional core, without shouting about it.

## Accessibility & Inclusion

Target **WCAG 2.1 AAA where practical** (AA as the non-negotiable floor):
push contrast to AAA wherever it doesn't compromise legitimate density. Honor
`prefers-reduced-motion` with crossfade/instant fallbacks on every animation,
provide full keyboard navigation with visible focus rings (the `ring` token),
and never rely on color alone to convey state — pair semantic color with icon,
text, or shape.
