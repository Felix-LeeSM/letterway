---
type: Agent Guide
title: Public World Guide
description: Seed and serialize public persona world state and catalog events without reading private user or letter tables.
tags: [agent-guide, go]
---

# Public World Guide

`internal/world/store` is the `L1` PostgreSQL store and worker for public
persona world state (`docs/architecture/backend-architecture.md#world-isolation`).

- Own `SeedWorld`, `Population.Sync`, public `persona_world_state`,
  `persona_episodes`, `persona_schedules`, and `persona_events`.
- Never import `internal/letters`, `internal/memory`, `internal/auth`, or
  `internal/httpapi` (enforced by `.golangci.yml` `world-isolation`) and never
  reference private tables in SQL literals (enforced by
  `internal/world/store/isolation_test.go#TestWorldSQLIsolation`).
- Fence worker writes with `lease_generation` and `version`. Avoid taking
  `app_settings FOR UPDATE` when the unlocked snapshot shows no scheduler
  transition or refresh is due.
- Run `go test -race ./internal/world/store/...` for package changes.
