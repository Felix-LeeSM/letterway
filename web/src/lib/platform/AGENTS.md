---
type: Agent Guide
title: Web Platform Adapters Guide
description: Thin HTTP transport, typed domain apiClient, WebAuthn Passkey, localStorage draft, and browser image-resize adapters under web/src/lib/platform/.
tags: [agent-guide, web, platform]
---

# `web/src/lib/platform/` Guide

This `L1` directory wraps browser and network APIs for `L3` state controllers
(`docs/architecture/web-architecture.md#layers`).

- `http.ts`: low-level same-origin `/api/*` `fetch` transport (`ApiError`, `HttpTransport`, `httpRequest`).
- `apiClient.ts`: typed domain API client (`createApiClient`, `apiClient`) owning every endpoint path, `encodeURIComponent`, HTTP verb, and `FormData` payload across `auth`, `mail`, `notes`, `profile`, `notifications`, and `admin`.
- `passkey.ts`: WebAuthn registration and authentication ceremonies built on `apiClient.auth`.
- `draftStorage.ts`: `localStorage` adapter for account-scoped letter drafts.
- `imageResize.ts`: browser EXIF-aware JPEG downscaling before upload.
- Keep `platform/` free of imports from `#lib/components`, `#lib/state`, `#lib/screens`, and `src/routes/`.
- Callers outside `platform/` import `#lib/platform/apiClient.ts`; raw `fetch(` and `#lib/platform/http.ts` imports outside `platform/` are rejected by `scripts/ci/web-arch.sh`.
