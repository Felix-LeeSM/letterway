---
type: Architecture
title: Web Architecture
description: Five-layer unidirectional frontend hierarchy, computation ownership rules, shadcn-svelte Cool Sage design system, and automated CI enforcement for heyagent web/.
tags: [architecture, web, design-system, svelte]
status: stable
---

# Web Architecture

`web/` uses a strict five-layer unidirectional architecture built on Svelte 5
Runes, Tailwind CSS 4, and `shadcn-svelte` primitives (`bits-ui`, `clsx`,
`tailwind-merge`, `tailwind-variants`) layered onto the Cool Sage (`T1`)
semantic token palette in `web/src/routes/layout.css`.

## Five-Layer Hierarchy <a id="layers"></a>

Dependencies flow strictly downward from `L4` to `L0`. Lower layers stay blind
to higher layers.

```text
L4  web/src/routes/** & web/src/lib/screens/*.svelte   (composition root & single-role screens)
       │
L3  web/src/lib/state/*.svelte.ts                      (Svelte 5 Runes controllers, injected I/O)
       │
L2  web/src/lib/components/ui/**                       (domain-blind shadcn-svelte primitives)
       │
L1  web/src/lib/platform/*.ts & web/src/lib/ui/*.ts    (HTTP/Passkey/storage/image & cn/motion/top-layer)
       │
L0  web/src/lib/domain/*.ts                            (pure rules, formatters, ViewModel projections)
```

| Layer | Directory | Owns | Forbidden imports |
| --- | --- | --- | --- |
| `L0` | `web/src/lib/domain/` | Pure domain types, filtering, time/money formatting, and ViewModel projections taking explicit timestamps | `platform`, `ui`, `components`, `state`, `screens`, `routes`, `svelte`, `$app`, clock, storage, network, DOM |
| `L1` | `web/src/lib/platform/`, `web/src/lib/ui/` | Thin HTTP transport (`http.ts`), typed domain client (`apiClient.ts`), browser adapters (`passkey`, `draftStorage`, `imageResize`), and UI foundation (`cn`, `motion`, `topLayerFrame`, `toast`) | `components`, `state`, `screens`, `routes` |
| `L2` | `web/src/lib/components/ui/` | Domain-blind `shadcn-svelte` primitives (`data-slot`, `tv()`, `cn()`) plus `ModalDialog`, `Photo`, `ToastLayer`, `ToastHost`, and `BottomSheet` | `domain`, `platform`, `state`, `screens`, `routes` |
| `L3` | `web/src/lib/state/` | Svelte 5 Runes state controllers accepting `{ api, storage, now }` dependencies and exposing `$derived` ViewModels and action methods | `components`, `screens`, `routes`, Tailwind class strings |
| `L4` | `web/src/lib/screens/`, `web/src/routes/` | Single-role declarative screens receiving pre-computed ViewModels and callbacks, wired by thin route composition roots | `platform` inside `screens/`, raw `<button>`/`<input>`/`<textarea>`/`<select>`/`<dialog>` outside `ui/` |

## Computation Ownership <a id="computation-ownership"></a>

Decide where every value is computed using three explicit rules:

1. **Domain, cross-entity, and time-dependent values compute upstream (`L0` -> `L3`)**:
   Sorting, filtering, unread counters, relative timestamps, currency/token
   formatting, budget gauge percentages, and card badges are computed in
   `web/src/lib/domain/` functions (taking explicit `atIso`/`nowIso` arguments)
   and exposed through `L3` `$derived` ViewModels. Screens render the ready
   ViewModel fields directly without calling `new Date()` or re-filtering arrays.
2. **Visual styling resolves only inside `L2` (`tv()` + `cn()`)**:
   `L0` and `L3` emit semantic intent enums such as `BadgeTone`
   (`'neutral' | 'accent' | 'info' | 'ok' | 'warn' | 'danger' | 'outline'`),
   never Tailwind class strings or legacy CSS class names. `L2` primitives map
   those enums to Cool Sage semantic tokens (`bg-accent-soft text-accent`,
   `bg-error-bg text-error-ink`).
3. **Ephemeral gesture and overlay micro-state stays colocated in the owning component**:
   Transient UI-only state such as sheet drag offset (`dragY`), photo lightbox
   zoom state, filter drawer toggle, or hover highlight stays local inside its
   owning `.svelte` file instead of polluting `L3` controllers.

## Design System (`shadcn-svelte` + Cool Sage) <a id="design-system"></a>

- `web/components.json` maps `shadcn-svelte` aliases onto `#lib/components/ui`
  and `#lib/ui/cn` (no vague `utils/` directory).
- `web/src/routes/layout.css` keeps `--accent: #166b5b` unchanged for existing
  Cool Sage visual identity and maps semantic tokens (`--background`,
  `--foreground`, `--primary`, `--primary-foreground`, `--secondary`, `--muted`,
  `--muted-foreground`, `--destructive`, `--border`, `--input`, `--ring`) onto
  Cool Sage variables.
- Every primitive under `web/src/lib/components/ui/` exposes `data-slot="<name>"`,
  merges caller `class` overrides through `cn()`, imports `tv` from
  `#lib/ui/cn.ts` (so `TW_MERGE_CONFIG` preserves custom `@theme` font-size and
  radius tokens alongside color tokens), uses explicit transition
  properties (`transition-colors`, `transition-[opacity,transform]`), and avoids
  `<style>` blocks (existing top-layer wrappers `ModalDialog.svelte` and
  `ToastLayer.svelte` remain allowlisted in `scripts/ci/tailwind-allowlist.txt`).
- `Button` defaults to `type="button"` when `href` is absent so form controls
  never submit accidentally, and exposes `bind:ref` for focus return.
- `ModalDialog.svelte` remains the sole `<dialog>` `showModal()` and
  `followFrame` owner (`scripts/ci/modal-dialog.sh`).

## State Controllers and Single-Role Screens <a id="state-controllers"></a>

- Each `L3` controller under `web/src/lib/state/*.svelte.ts` owns one cohesive
  workflow (`mailbox`, `thread`, `notes`, `profile`, `notifications`,
  `operator`) and accepts injected fakes so Vitest tests run deterministically
  without `vi.mock` or ambient clock reads.
- Each `L4` screen under `web/src/lib/screens/*.svelte` owns one visible surface
  (for example `SavedNotesScreen` separate from `NoteDetailSheet`, and
  `ProfileScreen` separate from `ProfileEditScreen`) and renders exclusively
  through `web/src/lib/components/ui/*` controls.

## Enforcement <a id="enforcement"></a>

| Rule | Tool | Location |
| --- | --- | --- |
| Pure domain and test isolation (no clock, storage, fetch, DOM) | Biome GritQL plugin | `web/pure-core.grit` |
| No `vi.mock` or `vi.doMock` | Biome GritQL plugin | `web/no-vi-mock.grit` |
| No explicit `any` | Biome `noExplicitAny` | `web/biome.jsonc` |
| Single modal primitive (`ModalDialog.svelte`) | `git grep` | `scripts/ci/modal-dialog.sh` |
| Tailwind cascade and zero unallowlisted `<style>` | Shell check | `scripts/ci/tailwind.sh` |
| Layer imports, `apiClient`/`fetch` boundary, `data-slot`, zero raw controls, zero legacy CSS classes, zero arbitrary px/hex utilities | Shell check | `scripts/ci/web-arch.sh` |
