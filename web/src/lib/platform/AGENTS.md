---
type: Agent Guide
title: Web Platform Adapters Guide
description: Thin HTTP, WebAuthn Passkey, localStorage draft, and browser image-resize adapters under web/src/lib/platform/.
tags: [agent-guide, web, platform]
---

# `web/src/lib/platform/` Guide

This `L1` directory wraps browser and network APIs for `L3` state controllers
(`docs/architecture/web-architecture.md#layers`).

- `http.ts`: same-origin `/api/*` `fetch` client (`credentials: 'same-origin'`, `cache: 'no-store'`).
- `passkey.ts`: WebAuthn registration and authentication ceremonies.
- `draftStorage.ts`: `localStorage` adapter for account-scoped letter drafts.
- `imageResize.ts`: browser EXIF-aware JPEG downscaling before upload.
- Keep `platform/` free of imports from `#lib/components`, `#lib/state`, `#lib/screens`, and `src/routes/`.
- Expose thin adapters that accept injected doubles in tests without `vi.mock`.
