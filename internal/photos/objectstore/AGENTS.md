---
type: Agent Guide
title: Object Storage Guide
description: Keep private upload reservations, static catalog sync, and OCI Object Storage access tied to immutable keys.
tags: [agent-guide, go]
---

# Object Storage Guide

`internal/photos/objectstore` is the `L1` OCI Object Storage adapter for
`heyagent-photos` (`docs/architecture/backend-architecture.md#layers`).

- Register immutable `users/<uuid>/{full,thumb}.jpg` keys in
  `object_deletions` before uploading bytes; attach both keys in the letter
  transaction before expiry.
- Reuse `internal/photos.Static` and `internal/photos.Normalize` for catalog
  preparation and JPEG EXIF stripping.
- Expose `Store` (holding `*Bucket` and `*pgxpool.Pool`) so `internal/httpapi`
  never touches `pgxpool.Pool`.
- Never return public or presigned bucket URLs; serve bytes only through the
  authorized `internal/httpapi` proxy. Test against local `httptest` servers.
- Run `go test -race ./internal/photos/objectstore/...` for package changes.
