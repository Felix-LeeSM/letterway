---
type: Agent Guide
title: Model Integrations Guide
description: Keep external AI model HTTP clients behind the paid Gemini Flex budget ledger.
tags: [agent-guide, go]
---

# Model Integrations Guide

`internal/genai` groups `L1` outbound model adapters
(`docs/architecture/backend-architecture.md#gemini-client`).

- Every concrete provider adapter lives in a named subdirectory such as
  `internal/genai/gemini`.
- Require a committed `internal/budget/store` reservation before any external
  model request leaves the process, and settle every call afterward.
- Never import `internal/httpapi` or log prompt, response, or credential data.
- Run `go test -race ./internal/genai/...` for package changes.
