---
type: Agent Guide
title: web Guide
description: SvelteKit static frontend for heyagent, covering build output, Biome, svelte-check, and Vitest gates, UI rules, the pure domain layer, and web testing specifics.
tags: [agent-guide, web]
---

# `web/` Guide

`web/` is the SvelteKit frontend. `@sveltejs/adapter-static` writes the site to
`web/build/` (fallback page `200.html`, set in `web/vite.config.ts`), and the Go
binary built with `go build -tags release ./cmd/heyagent` embeds and serves that output (`docs/plans/heyagent.md#goals`).
There is no separate frontend server in production. In development,
`mise run web` serves on port 5173 and proxies `/api` to the Go server that
`mise run api` starts on `HEYAGENT_ADDR` (default `:8080`), set in
`web/vite.config.ts` `server.proxy`.

- Tool versions: Node and pnpm are pinned in the repository-root `.mise.toml`
  and repeated in `web/package.json` (`packageManager`, `engines`).
- Checks, all run by `scripts/ci/web.sh`: `pnpm check` (svelte-check),
  `pnpm lint` (Biome, config `web/biome.jsonc`), `pnpm test` (Vitest),
  `pnpm build`. `pnpm lint:fix` applies Biome formatting and safe fixes.
- Styling uses Tailwind CSS 4 through `@tailwindcss/vite`. Tone tokens
  (`T1`) live as CSS variables in `web/src/routes/layout.css`, and its
  `@theme inline` block maps them to Tailwind names (`bg-card`, `text-ink-1`,
  `bg-accent-soft`), so utilities follow the active `data-tone`. Sizes use the
  rem-based Tailwind scale and the `@theme` text and radius tokens there
  (`text-caption`, `rounded-tile`), not px values.
- Color UI principles for `web/src/routes/layout.css` tokens (`T1`) and
  components: apply 60-30-10 proportion (`--canvas`/`--card`/`--tile` neutrals
  for chrome and containers, `--accent` for focus). Use `--error-*` for errors,
  `--confirm-*` for confirmation alerts, and
  enforce WCAG >= 4.5:1 text contrast, >= 3:1 non-text graphic contrast, and a
  non-color cue (dot, dashed guide, or label) for status comparisons.

## UI Rules <a id="ui-rules"></a>

- Style components only with Tailwind classes. An inline `style=` may only
  pass a CSS custom property for a runtime value (`style="--w: {pct}%"` with
  `w-(--w)`), because Tailwind generates CSS only for class names written
  verbatim in source. In `web/src/routes/layout.css`, place element resets
  inside `@layer base` and reusable classes (`.w-card`, `.pp-*`) inside
  `@layer components` so they never override Tailwind `@layer utilities`.
  `scripts/ci/tailwind.sh` enforces both rules.
- Render every photo with `web/src/lib/components/ui/Photo.svelte`, and give
  it a `class` that fixes the box before the image loads: a fixed size
  (`size-*`, or `w-*` with `h-*`) or an aspect ratio (`aspect-4/3`). Reviews
  check the box rule, because grep cannot.
- Every interactive element exposes an accessible name. Icon-only buttons carry
  `aria-label`; inputs use `<label for>` or `aria-label`; decorative icons next
  to visible text get `aria-hidden="true"`.
- User-controlled text (letters, notes, profile text, display names)
  never widens the page at 360px wide or wider: wrap with
  `[overflow-wrap:anywhere]`, truncate single-line values with `truncate` plus
  `title`, and give page-level grids `grid-cols-[minmax(0,1fr)]`. A component
  that renders user text gets a browser check with a 200-character unbroken
  value asserting `document.documentElement.scrollWidth <= innerWidth`.
- Layouts hold at 150% text size at 320px wide or wider.
- Build every modal surface (modals, bottom sheets) with
  `web/src/lib/components/ui/ModalDialog.svelte`. It opens a
  native `<dialog>` with `showModal()`, which makes the page behind it `inert`
  and keeps Tab inside; focuses the dialog on open; turns Escape and backdrop
  taps into `onClose`; keeps the dialog mounted until the panel's outro
  transition ends; and returns focus to the opener.
  `scripts/ci/modal-dialog.sh` rejects `<dialog>`, `role="dialog"`, and
  `aria-modal` anywhere else in `web/src/`.
- Show non-modal floating surfaces (toasts, menus, tooltips) with the
  `popover` attribute so they sit in the top layer instead of fighting
  `z-index`, and leave focus where it is. Toasts render inside
  `web/src/lib/components/ui/ToastLayer.svelte` (`popover="manual"`), which
  re-raises itself on each new toast so it shows above an open sheet; while a
  modal is open the toast stays visible but not clickable, because the browser
  makes everything outside the modal `inert`.
- Top-layer surfaces follow the preview phone frame through
  `web/src/lib/ui/topLayerFrame.ts#followFrame`, which reads the
  `data-modal-area` and `data-modal-frame` elements in
  `web/src/routes/+page.svelte`.
- When content stays in the DOM but is hidden with CSS (zero height, zero
  opacity, off-screen transform), set `inert` under the same condition, for
  example `inert={!open}`, so its controls leave the Tab order and the
  accessibility tree. Content removed with `{#if}` needs nothing; Svelte also
  marks elements `inert` during their outro transitions.
- Animate overlays and transient surfaces (modals, bottom sheets, toasts,
  popovers, dropdown menus) on both mount and unmount by default unless a task
  explicitly opts out; use explicit properties (`opacity`, `transform`) instead of
  `transition-all` and honor `@media (prefers-reduced-motion: reduce)`.

## Pure Core <a id="pure-core"></a>

- `web/src/lib/domain/` holds pure functions and types: same input, same
  output, no clock, randomness, timers, storage, network, or DOM.
- `docs/architecture/web-architecture.md` defines the five-layer frontend
  hierarchy (`L0 domain`, `L1 platform/ui`, `L2 components/ui`, `L3 state`,
  `L4 screens/routes`), the computation ownership rules, and the `shadcn-svelte`
  catalog rules (`web/src/lib/components/ui/AGENTS.md`,
  `web/src/lib/platform/AGENTS.md`, `web/src/lib/state/AGENTS.md`,
  `web/src/lib/screens/AGENTS.md`). `scripts/ci/web-arch.sh` enforces these
  boundaries in CI.
- `web/src/lib/state/`, `web/src/routes/`, and components own those effects
  and pass values into domain functions as arguments.
- `web/pure-core.grit` (Biome plugin in `web/biome.jsonc`) rejects
  `Date.now()`, `new Date()` without arguments, `Math.random()`, `fetch`,
  timers, `localStorage`, `sessionStorage`, `window.*`, and `document.*` in
  `web/src/lib/domain/` and in `*.test.ts` files.

## Web Testing <a id="web-testing"></a>

`docs/architecture/testing.md` holds the full rules; these are the web
specifics.

- Test domain functions with input/output tables and fixed dates such as
  `2026-12-02`.
- Test application state through its public methods and resulting state.
- Pass fakes in as arguments; `web/no-vi-mock.grit` rejects `vi.mock` and
  `vi.doMock`.
- Query rendered UI by role and accessible name, and keep
  `tests/browser_layout_test.py` passing for the `web/AGENTS.md#ui-rules`
  overflow and text size checks.
