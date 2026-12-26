---
type: Agent Guide
title: Budget Store Guide
description: Serialize Gemini Flex ledger reservations, settlements, releases, and settings changes under the app_settings lock.
tags: [agent-guide, go]
---

# Budget Store Guide

`internal/budget/store` is the `L1` PostgreSQL ledger for `app_settings` and
`ai_budget_ledger` (`docs/architecture/backend-architecture.md#locks-and-fencing`).

- Serialize every reservation, settlement, release, and settings update under
  `SELECT singleton FROM app_settings FOR UPDATE`.
- When token usage is unknown after a failed call, `Settle` writes
  `status = 'failed'`, `settled_micros = NULL`, and the canonical `error_code`
  so the `005_budget.sql` check constraint holds while
  `COALESCE(settled_micros, reserved_micros)` keeps charging the reservation.
- Do not import `internal/letters` or query `reply_jobs` (enforced by
  `.golangci.yml` `depguard` rule `budget-store-isolation`). Run budget-hold
  reevaluation through the injected `Ledger.Reevaluate` hook.
- Do not import `net/http` or `internal/httpapi` in production files.
- Run `go test -race ./internal/budget/store/...` for package changes.
