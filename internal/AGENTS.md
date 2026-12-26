---
type: Agent Guide
title: internal Guide
description: Go four-layer package map under internal/, pure core and shell isolation rules, and Go testing rules for heyagent.
tags: [agent-guide, go]
---

# `internal/` Guide

`internal/` holds the Go implementation wired together by `cmd/heyagent` (`L3`).
See `docs/architecture/backend-architecture.md#layers` for the full four-layer
hierarchy, error-code table, lock order, and enforcement matrix.

## Package Map <a id="package-map"></a>

Use `docs/plans/heyagent/architecture.md#package-map` for the full product map.

- **L0 pure core**: `internal/auth`, `internal/persona`, `internal/world`,
  `internal/memory`, `internal/letters`, `internal/budget`, and
  `internal/photos`. Static embedded persona sheets live outside `internal/` in
  `personas/`, and static built frontend assets live in `web/`.
- **L1 stores & external adapters**: `internal/db` (migrations/pool, zero domain
  imports), `internal/auth/store`, `internal/budget/store`,
  `internal/letters/store`, `internal/world/store`, `internal/genai/gemini`,
  `internal/photos/objectstore`, and `internal/db/dbtest`.
- **L2 HTTP transport**: `internal/httpapi` (routes, cookies, CSRF `Origin`,
  JSON/multipart codecs, explicit status mapping, zero `pgx`/`db` imports).

## Pure Core <a id="pure-core"></a>

- A core package takes time, randomness, and loaded data as arguments and
  returns decisions, typed `ErrorCode` constants, and new values. It does not
  log.
- `.golangci.yml` `depguard` rule `pure-core` blocks I/O packages (`os`,
  `os/exec`, `syscall`, `net`, `net/http`, `database/sql`, `log`, `log/slog`,
  `crypto/rand`, `math/rand`, `math/rand/v2`, Postgres, AWS, Gemini SDKs) and
  all upward `internal/*` imports in L0 packages.
- `.golangci.yml` `forbidigo` blocks `time.Now`, `time.Since`, and `time.Until`
  outside `cmd/` (and elapsed checks in `*_test.go`).
- Additional `depguard` rules (`db-layer`, `world-isolation`, `httpapi-no-db`,
  `store-no-http`, `budget-store-isolation`) enforce boundaries across L1 and
  L2.

## Go Testing <a id="go-testing"></a>

`docs/architecture/testing.md` holds the full rules; these are the Go
specifics.

- Test core packages with table-driven input/output tests and no doubles.
- Test `store` packages against real Postgres through `HEYAGENT_TEST_DSN`, each
  test in its own isolated schema via `internal/db/dbtest`.
- Test `gemini` and `objectstore` against local `net/http/httptest` servers;
  `scripts/ci/test-isolation.sh` rejects real hosts in tests.
- Start race tests together with a barrier and assert the final Postgres
  invariant; `scripts/ci/go.sh` runs `go test -race ./...`.
- Helpers call `t.Helper()`; stateless tests call `t.Parallel()`; tests that
  share Postgres tables or call `t.Setenv` stay serial.
