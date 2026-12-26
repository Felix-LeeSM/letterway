---
type: Agent Guide
title: Account Store Guide
description: Persist registration, login, passkey credentials, profiles, admin codes, and sessions in PostgreSQL.
tags: [agent-guide, go]
---

# Account Store Guide

`internal/auth/store` is the `L1` PostgreSQL adapter for account and session
state (`docs/architecture/backend-architecture.md#layers`).

- Own SQL queries for `users`, `user_profiles`, `passkey_credentials`,
  `invite_codes`, `recovery_codes`, `sessions`, and `ceremonies`.
- Translate `pgx.ErrNoRows` into `ErrDenied` (auth lookups) or `ErrNotFound`
  (profile lookups), and PostgreSQL constraint codes (`22*`/`23*`) into
  `ErrConflict`, while letting connection/timeout errors propagate for `503`.
- Do not import `net/http` or `internal/httpapi` (enforced by `.golangci.yml`
  `depguard` rule `store-no-http`).
- Keep validation rules in `internal/auth`. Run
  `go test -race ./internal/auth/store/...` for package changes.
