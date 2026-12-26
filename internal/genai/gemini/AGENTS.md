---
type: Agent Guide
title: Gemini Guide
description: Send bounded paid Gemini Flex requests only after a committed budget reservation and settle failures with canonical error codes.
tags: [agent-guide, go]
---

# Gemini Guide

`internal/genai/gemini` is the `L1` external adapter for paid Gemini Flex calls
(`docs/architecture/backend-architecture.md#gemini-client`).

- Reuse the `*http.Client` stored on `Client` (defaulting to a 15-minute
  timeout with redirects disabled when nil).
- Always reserve budget via `Ledger.ReserveWith` before sending any HTTP
  request, enforce `serviceTier: "flex"`, and never log prompts, images, or API
  keys.
- Settle every call after sending; on failure with unknown token usage, record
  `status = 'failed'` with the canonical error code (`E_TIMEOUT`, `E_WORLD`, or
  `E_GENERATION`).
- Test against local `net/http/httptest` servers only. Run
  `go test -race ./internal/genai/gemini/...` for package changes.
