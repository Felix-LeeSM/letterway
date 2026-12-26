---
type: Agent Guide
title: Database Test Guide
description: Create a disposable migrated PostgreSQL schema per test using HEYAGENT_TEST_DSN.
tags: [agent-guide, go]
---

# Database Test Guide

`internal/db/dbtest` provides PostgreSQL test isolation helpers for `L1` store
and `L2` HTTP integration tests (`docs/architecture/testing.md#test-doubles`).

- `Open(t)` reads `HEYAGENT_TEST_DSN`, creates a unique schema, runs forward
  migrations from `internal/db`, and drops the schema in `t.Cleanup`.
- Keep test helpers calling `t.Helper()`. Never point `HEYAGENT_TEST_DSN` at
  shared or production databases.
- Run `scripts/ci/go.sh` to start a disposable PostgreSQL 17 container when
  `HEYAGENT_TEST_DSN` is unset.
