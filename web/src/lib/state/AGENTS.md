---
type: Agent Guide
title: Web State Controllers Guide
description: Svelte 5 Runes state controllers with injected I/O dependencies and derived ViewModels under web/src/lib/state/.
tags: [agent-guide, web, state]
---

# `web/src/lib/state/` Guide

This `L3` directory owns Svelte 5 Runes controllers (`mailbox`, `thread`,
`notes`, `profile`, `notifications`, `operator`) that bridge `L1` adapters and
`L0` pure projections to `L4` screens
(`docs/architecture/web-architecture.md#state-controllers`).

- Accept `{ api, storage, nowIso, notify }` dependencies so Vitest tests inject
  pure fakes without `vi.mock` or ambient clock reads.
- Expose pre-computed `$derived` ViewModels and semantic enums (`BadgeTone`),
  never Tailwind class strings.
- Keep imports strictly downward: forbid imports from `#lib/components`,
  `#lib/screens`, and `src/routes/`.
