---
type: Agent Guide
title: HTTP Guide
description: Handle HTTP routes, session cookies, CSRF origin checks, and safe error-to-status mapping without direct database access.
tags: [agent-guide, go]
---

# HTTP Guide

`internal/httpapi` is the `L2` HTTP transport layer
(`docs/architecture/backend-architecture.md#layers`).

- Register routes, check sessions and `Origin` CSRF headers, decode JSON and
  multipart bodies, call `L0` validators, and delegate persistence to `L1`
  store structs (`Accounts`, `Mail`, `World`, `Budget`, `Storage`).
- Do not import `github.com/jackc/pgx`, `database/sql`, or `internal/db` in
  production files (enforced by `.golangci.yml` `depguard` rule `httpapi-no-db`).
- Map domain sentinel errors explicitly (`ErrDenied` -> `401`, `ErrNotFound` ->
  `404` or `403` for photo attachments, `ErrConflict`/`budget.ErrLimit` ->
  `409`) and return `503 Service Unavailable` for database outages.
- Run `go test -race ./internal/httpapi/...` for package changes.
