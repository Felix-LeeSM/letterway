---
type: Agent Guide
title: Web Screens Guide
description: Single-role declarative screens composed strictly from shadcn-svelte UI primitives under web/src/lib/screens/.
tags: [agent-guide, web, screens]
---

# `web/src/lib/screens/` Guide

This `L4` directory holds single-role presentational screens and widgets
(`docs/architecture/web-architecture.md#layers`).

- Build every interactive control from `web/src/lib/components/ui/*`
  (`Button`, `Badge`, `Card`, `Input`, `Textarea`, `Label`, `NativeSelect`,
  `Checkbox`, `FileTrigger`, `Separator`, `BottomSheet`, `ActionBar`,
  `ModalDialog`, `Photo`, `ToastHost`).
- Keep raw `<button>`, `<input>`, `<textarea>`, `<select>`, and `<dialog>`
  tags out of `screens/` and `routes/`.
- Keep `screens/` free of legacy classes (`t-mini-btn`, `text-btn`,
  `icon-btn`, `soft-cta`, `status-chip`) and arbitrary px/hex utilities.
- Read server/storage state through `L3` controllers (`#lib/state/*`), keeping
  `#lib/platform/*` out of screen rendering logic (`scripts/ci/web-arch.sh`).
