---
type: Architecture
title: Testing Principles
description: Contract-only test failures, assertion order, test doubles, determinism, expected values, readability, and the lint rules that enforce them in heyagent.
tags: [architecture, testing]
status: stable
---

# Testing Principles

Read this before writing or changing a test in `web/`, `internal/`, `cmd/`, or
`tests/`. Root `AGENTS.md#testing-principles` holds the short form; area rules
live in `web/AGENTS.md#web-testing` and `internal/AGENTS.md#go-testing`.
Sources: Martin Fowler, "Mocks Aren't Stubs"; Titus Winters et al., "Software
Engineering at Google", testing chapters; Vladimir Khorikov, "Unit Testing
Principles, Practices, and Patterns"; Kent Beck, "Test Desiderata".

## Contract-Only Failures <a id="contract-only"></a>

A test fails when a contract changes, and only then. Ask two questions of every
test:

- Would a contract-preserving refactor break it? Renaming or inlining a private
  helper, reordering internal calls, replacing a data structure, or moving a
  computation into SQL must leave the test green. If it breaks, the test is
  coupled to implementation details.
- Would a contract break pass it? An off-by-one date boundary, wrong rounding,
  or a missing authorization check must turn the test red. If it stays green,
  the test protects nothing.

## Public Contract vs Implementation Details <a id="public-contract"></a>

The contract is what a caller or user can observe: inputs and outputs of an
exported function, HTTP status and body, rows and objects persisted after the
operation, and the DOM queried by role and accessible name. Product decisions
written down as rules are contracts too: `E_*` error codes, the 14-day idle
boundary, model price tables, and accessible names such as the `내 프로필` button.

Implementation details are how the contract is met: private functions and
fields, call counts and order, intermediate shapes, which query ran, and
incidental UI copy such as a toast sentence.

For delivery, verify that a draft is hidden before delivery and visible
afterward with the expected notification. Avoid checking private helper calls.

Test an internal pure helper directly only when its input space would explode
through the public API, as `cmd/doclint/main_test.go#TestRelPath` does.

## Assertion Order <a id="assertion-order"></a>

1. Output: the return value of a pure function.
2. State: Postgres rows, HTTP responses, application state, DOM geometry.
3. Communication: a sent request or message, only at an unmanaged external
   boundary where no state shows the outcome: Gemini requests (tier,
   retry count, headers), OCI Object Storage calls, and log output checked for
   leaked personal data through an in-memory `slog.Handler`.

## Test Doubles <a id="test-doubles"></a>

- Use real collaborators inside the codebase and real Postgres through
  `HEYAGENT_TEST_DSN`.
- Replace Gemini and OCI Object Storage with a local
  `net/http/httptest` server that keeps state and records requests.
- Build fixtures from synthetic data only.
- In `web/`, pass a fake in as an argument instead of replacing a module.

## Verify Each Rule Once <a id="verify-once"></a>

Verify a rule at the package that owns it: the idle pause boundary table lives
with the world scheduler, not again in HTTP and browser tests. Re-check in a higher
layer only for critical wiring (budget reservation cannot be bypassed,
unauthorized photo access is refused, 360px overflow) with one or two
representative cases. A change to one rule then edits one test file.

## Determinism <a id="determinism"></a>

Time, randomness, timers, storage, network, and DOM enter pure code as
arguments. Go code reads the clock only in `cmd/`; web pure code and tests use
fixed values such as `2026-12-02`. Synchronize
concurrent tests with channels or barriers, never with sleeps.

## Expected Values and Regression Evidence <a id="expected-values"></a>

Write expected values as constants computed by hand from the plan
(14 days × 24 hours = `336` hours), never by calling the production formula. Watch
each new regression test fail on the code before the fix.

## Concurrency <a id="concurrency"></a>

Start contenders together with a barrier against real Postgres and assert the
final invariant (reserved budget total, zero double claims). `go test -race`
runs in CI.

## Readability <a id="readability"></a>

The test body alone shows the relevant Given, the action, and the expected
value (DAMP: descriptive and meaningful phrases over DRY). Keep a base fixture
and write only the differences per test, as
`cmd/doclint/main_test.go#validBundle` does. Use Given-When-Then comments for
multi-step scenarios and plain tables for one-line input/output cases. Repeat
three setup lines rather than hide them behind a flag-driven helper.

## No Skips <a id="no-skips"></a>

Fix a failing or slow test at the cause. Skipping, focusing, loosening an
assertion, or raising a timeout to get a green run is not a fix.

## Enforcement <a id="enforcement"></a>

| Rule | Tool | Where |
| --- | --- | --- |
| No mock frameworks in Go | `depguard` rule `no-mock-frameworks` | `.golangci.yml` |
| No `vi.mock` or `vi.doMock` | Biome plugin | `web/no-vi-mock.grit` |
| No real Gemini or OCI host in tests | `git grep` | `scripts/ci/test-isolation.sh` |
| Go clock read only in `cmd/` (`time.Now`, `time.Since`, `time.Until`) | `forbidigo` | `.golangci.yml` |
| Pure Go packages import no I/O or upward layers | `depguard` rule `pure-core` | `.golangci.yml` |
| `internal/db` imports no domain packages | `depguard` rule `db-layer` | `.golangci.yml` |
| `internal/world/**` imports no private packages | `depguard` rule `world-isolation` | `.golangci.yml` |
| `internal/world/**` SQL literals reference no private tables | AST test `TestWorldSQLIsolation` | `internal/world/store/isolation_test.go` |
| `internal/httpapi` imports no `pgx`, `database/sql`, or `internal/db` | `depguard` rule `httpapi-no-db` | `.golangci.yml` |
| `internal/*/store` imports no `net/http` or `internal/httpapi` | `depguard` rule `store-no-http` | `.golangci.yml` |
| `internal/budget/store` imports no `internal/letters` | `depguard` rule `budget-store-isolation` | `.golangci.yml` |
| Web pure code and tests read no clock, randomness, timers, storage, network, or DOM | Biome plugin | `web/pure-core.grit` |
| No `t.Skip`; no `it.skip` or `.only` | `forbidigo`; Biome `noSkippedTests`, `noFocusedTests` | `.golangci.yml`, `web/biome.jsonc` |
| Helpers call `t.Helper()` | `thelper` | `.golangci.yml` |
| Races | `go test -race ./...` | `scripts/ci/go.sh` |
| Web 5-layer imports, `data-slot`, `ui/*` controls, zero legacy CSS classes, zero arbitrary px/hex utilities | Shell check | `scripts/ci/web-arch.sh` |

Lift one of these bans only in the PR that needs it, with the reason in the PR
body, and update this table in the same PR.
